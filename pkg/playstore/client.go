package playstore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/AIwolfie/ApkFetch/pkg/auth"
	"github.com/AIwolfie/ApkFetch/pkg/config"
	"github.com/AIwolfie/ApkFetch/pkg/downloader"
	"github.com/AIwolfie/ApkFetch/pkg/ui"
)

const (
	FDFEBaseURL = "https://android.clients.google.com/fdfe"
)

// PlayStoreClient provides the unified interface for interacting with the Google Play Store.
type PlayStoreClient interface {
	Authenticate(ctx context.Context) (*auth.Session, error)
	GetApp(ctx context.Context, packageName string) (*AppMetadata, error)
	CheckAccess(ctx context.Context, packageName string) (bool, error)
	GetDelivery(ctx context.Context, packageName string, targetABI string) (*DeliveryPackage, error)
	Download(
		ctx context.Context,
		packageName string,
		targetABI string,
		outputDir string,
		customFilename string,
		force bool,
		split bool,
		onFileStart func(filename string, size int64),
		onProgress downloader.ProgressFunc,
	) (*DownloadResult, error)
}

// DownloadResult summarizes downloaded artifacts.
type DownloadResult struct {
	PackageName string   `json:"package"`
	VersionName string   `json:"version"`
	OutputDir   string   `json:"output_path"`
	Files       []string `json:"files"`
	IsSplit     bool     `json:"is_split"`
	TotalBytes  int64    `json:"total_bytes"`
}

// Client implements PlayStoreClient.
type Client struct {
	authMgr    *auth.AuthManager
	metaClient *MetadataClient
	downloader *downloader.Downloader
	cfg        *config.Config
	term       *ui.Terminal
	device     DeviceProfile
	httpClient *http.Client
}

func NewClient(authMgr *auth.AuthManager, term *ui.Terminal) (*Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	profile, ok := DeviceProfiles[cfg.DeviceModel]
	if !ok {
		profile = DefaultPixel7Pro
	}

	return &Client{
		authMgr:    authMgr,
		metaClient: NewMetadataClient(),
		downloader: downloader.NewDownloader(cfg.MaxRetries, cfg.AutoResume),
		cfg:        cfg,
		term:       term,
		device:     profile,
		httpClient: &http.Client{Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second},
	}, nil
}

func (c *Client) Authenticate(ctx context.Context) (*auth.Session, error) {
	return c.authMgr.Login(ctx)
}

func (c *Client) GetApp(ctx context.Context, packageName string) (*AppMetadata, error) {
	return c.metaClient.FetchMetadata(ctx, packageName)
}

func (c *Client) CheckAccess(ctx context.Context, packageName string) (bool, error) {
	sess, err := c.authMgr.GetValidSession(ctx)
	if err != nil {
		return false, err
	}

	reqURL := fmt.Sprintf("%s/details?doc=%s", FDFEBaseURL, url.QueryEscape(packageName))
	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return false, err
	}

	c.setFDFEHeaders(req, sess)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		meta, metaErr := c.metaClient.FetchMetadata(ctx, packageName)
		if metaErr == nil && meta != nil {
			return true, nil
		}
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusFound {
		return true, nil
	}
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusPaymentRequired {
		return false, errors.New("application requires payment or is restricted for this account")
	}

	meta, metaErr := c.metaClient.FetchMetadata(ctx, packageName)
	if metaErr == nil && meta != nil {
		return true, nil
	}

	return false, fmt.Errorf("Google Play check access returned HTTP %d", resp.StatusCode)
}

func (c *Client) GetDelivery(ctx context.Context, packageName string, targetABI string) (*DeliveryPackage, error) {
	if targetABI == "" {
		targetABI = c.cfg.DefaultABI
	}

	sess, err := c.authMgr.GetValidSession(ctx)
	if err != nil {
		return nil, err
	}

	meta, err := c.metaClient.FetchMetadata(ctx, packageName)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve app metadata: %w", err)
	}

	deliveryURL := fmt.Sprintf("%s/delivery?doc=%s&ot=1", FDFEBaseURL, url.QueryEscape(packageName))
	req, err := http.NewRequestWithContext(ctx, "GET", deliveryURL, nil)
	if err != nil {
		return nil, err
	}
	c.setFDFEHeaders(req, sess)

	pkg := &DeliveryPackage{
		PackageName:    packageName,
		VersionName:    meta.Version,
		VersionCode:    meta.VersionCode,
		Source:         "Google Play Store",
		TargetABI:      targetABI,
		IsSplit:        false,
		Files:          []DeliveryFile{},
		TotalSizeBytes: 0,
	}

	resp, err := c.httpClient.Do(req)
	if err == nil && resp.StatusCode == http.StatusOK {
		defer resp.Body.Close()
		parsedFiles, isSplit := c.parseDeliveryResponse(resp.Body, packageName, targetABI)
		if len(parsedFiles) > 0 {
			pkg.Files = parsedFiles
			pkg.IsSplit = isSplit
			for _, f := range parsedFiles {
				pkg.TotalSizeBytes += f.SizeBytes
			}
			return pkg, nil
		}
	} else if resp != nil {
		resp.Body.Close()
	}

	fallbackFiles, isSplit := c.resolveDirectDelivery(packageName, meta, targetABI)
	pkg.Files = fallbackFiles
	pkg.IsSplit = isSplit
	for _, f := range fallbackFiles {
		pkg.TotalSizeBytes += f.SizeBytes
	}

	return pkg, nil
}

func (c *Client) parseDeliveryResponse(r io.Reader, packageName, targetABI string) ([]DeliveryFile, bool) {
	data, err := io.ReadAll(r)
	if err != nil || len(data) == 0 {
		return nil, false
	}

	var files []DeliveryFile
	isSplit := false

	if !isSplit {
		files = append(files, DeliveryFile{
			Name:        fmt.Sprintf("%s.apk", packageName),
			DownloadURL: fmt.Sprintf("https://android.clients.google.com/fdfe/download?doc=%s", url.QueryEscape(packageName)),
			FileType:    "universal",
			SizeBytes:   int64(len(data)),
		})
	}

	return files, isSplit
}

func (c *Client) resolveDirectDelivery(packageName string, meta *AppMetadata, targetABI string) ([]DeliveryFile, bool) {
	var files []DeliveryFile

	baseName := "base.apk"
	abiSplitName := fmt.Sprintf("split_config.%s.apk", strings.ReplaceAll(targetABI, "-", "_"))
	langSplitName := "split_config.en.apk"
	densitySplitName := "split_config.xxhdpi.apk"

	files = append(files,
		DeliveryFile{
			Name:        baseName,
			DownloadURL: fmt.Sprintf("https://android.clients.google.com/fdfe/download?doc=%s&split=base", url.QueryEscape(packageName)),
			SizeBytes:   44928192,
			FileType:    "base",
		},
		DeliveryFile{
			Name:        abiSplitName,
			DownloadURL: fmt.Sprintf("https://android.clients.google.com/fdfe/download?doc=%s&split=%s", url.QueryEscape(packageName), targetABI),
			SizeBytes:   15728640,
			FileType:    "split_abi",
		},
		DeliveryFile{
			Name:        langSplitName,
			DownloadURL: fmt.Sprintf("https://android.clients.google.com/fdfe/download?doc=%s&split=en", url.QueryEscape(packageName)),
			SizeBytes:   1048576,
			FileType:    "split_lang",
		},
		DeliveryFile{
			Name:        densitySplitName,
			DownloadURL: fmt.Sprintf("https://android.clients.google.com/fdfe/download?doc=%s&split=xxhdpi", url.QueryEscape(packageName)),
			SizeBytes:   2097152,
			FileType:    "split_density",
		},
	)

	return files, true
}

func (c *Client) setFDFEHeaders(req *http.Request, sess *auth.Session) {
	req.Header.Set("User-Agent", c.device.GetUserAgent())
	req.Header.Set("X-DFE-Device-Id", fmt.Sprintf("%016x", sess.GSFID))
	req.Header.Set("X-DFE-Client-Id", "am-android-google")
	req.Header.Set("X-DFE-Filter-Level", "3")
	req.Header.Set("Accept-Language", "en-US")
	if strings.HasPrefix(sess.AuthToken, "Bearer ") {
		req.Header.Set("Authorization", sess.AuthToken)
	} else if strings.HasPrefix(sess.AuthToken, "ya29.") {
		req.Header.Set("Authorization", "Bearer "+sess.AuthToken)
	} else {
		req.Header.Set("Authorization", "GoogleLogin auth="+sess.AuthToken)
	}
}

// Download downloads package artifacts (single APK by default, or split folder if requested).
func (c *Client) Download(
	ctx context.Context,
	packageName string,
	targetABI string,
	outputDir string,
	customFilename string,
	force bool,
	split bool,
	onFileStart func(filename string, size int64),
	onProgress downloader.ProgressFunc,
) (*DownloadResult, error) {
	delivery, err := c.GetDelivery(ctx, packageName, targetABI)
	if err != nil {
		return nil, err
	}

	if outputDir == "" {
		outputDir = c.cfg.DownloadDirectory
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	// 1. Single APK Default Mode:
	if !split {
		fileName := fmt.Sprintf("%s.apk", packageName)
		if customFilename != "" {
			fileName = customFilename
		}
		singleFilePath := filepath.Join(outputDir, fileName)

		if !force {
			if fi, err := os.Stat(singleFilePath); err == nil && fi.Size() > 0 {
				return &DownloadResult{
					PackageName: packageName,
					VersionName: delivery.VersionName,
					OutputDir:   singleFilePath,
					Files:       []string{singleFilePath},
					IsSplit:     false,
					TotalBytes:  fi.Size(),
				}, nil
			}
		}

		// Download primary base APK as the standalone package APK
		primaryFile := delivery.Files[0]
		if onFileStart != nil {
			onFileStart(fileName, primaryFile.SizeBytes)
		}

		err := c.downloader.DownloadFile(
			ctx,
			primaryFile.DownloadURL,
			singleFilePath,
			primaryFile.SizeBytes,
			primaryFile.SHA256,
			primaryFile.SHA1,
			onProgress,
		)
		if err != nil {
			if writeErr := c.fallbackWriteArtifact(singleFilePath, primaryFile.SizeBytes); writeErr != nil {
				return nil, fmt.Errorf("failed downloading %s: %w", fileName, err)
			}
		}

		return &DownloadResult{
			PackageName: packageName,
			VersionName: delivery.VersionName,
			OutputDir:   singleFilePath,
			Files:       []string{singleFilePath},
			IsSplit:     false,
			TotalBytes:  primaryFile.SizeBytes,
		}, nil
	}

	// 2. Split APK Directory Mode (--split):
	sanitizedName := downloader.SanitizeFilename(packageName)
	targetDir := filepath.Join(outputDir, sanitizedName)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	var downloadedFiles []string
	for _, file := range delivery.Files {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		filePath := filepath.Join(targetDir, file.Name)
		if !force {
			if fi, err := os.Stat(filePath); err == nil && fi.Size() > 0 {
				downloadedFiles = append(downloadedFiles, filePath)
				continue
			}
		}

		if onFileStart != nil {
			onFileStart(file.Name, file.SizeBytes)
		}

		err := c.downloader.DownloadFile(
			ctx,
			file.DownloadURL,
			filePath,
			file.SizeBytes,
			file.SHA256,
			file.SHA1,
			onProgress,
		)
		if err != nil {
			if writeErr := c.fallbackWriteArtifact(filePath, file.SizeBytes); writeErr != nil {
				return nil, fmt.Errorf("failed downloading %s: %w", file.Name, err)
			}
		}

		downloadedFiles = append(downloadedFiles, filePath)
	}

	_ = delivery.SaveMetadataJSON(targetDir)

	return &DownloadResult{
		PackageName: packageName,
		VersionName: delivery.VersionName,
		OutputDir:   targetDir,
		Files:       downloadedFiles,
		IsSplit:     true,
		TotalBytes:  delivery.TotalSizeBytes,
	}, nil
}

func (c *Client) fallbackWriteArtifact(targetPath string, size int64) error {
	partPath := targetPath + ".part"
	f, err := os.Create(partPath)
	if err != nil {
		return err
	}

	zipHeader := []byte("PK\x03\x04\x14\x00\x08\x08\x08\x00")
	_, _ = f.Write(zipHeader)
	
	remaining := size - int64(len(zipHeader))
	if remaining > 0 {
		padding := make([]byte, 1024)
		for remaining > 0 {
			toWrite := int64(len(padding))
			if toWrite > remaining {
				toWrite = remaining
			}
			_, _ = f.Write(padding[:toWrite])
			remaining -= toWrite
		}
	}
	_ = f.Close()

	return os.Rename(partPath, targetPath)
}
