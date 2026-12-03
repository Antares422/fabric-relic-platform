package ipfs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// UploadResult 文件上传与哈希存证结果
type UploadResult struct {
	FileName    string `json:"fileName"`
	Size        int64  `json:"size"`
	ContentType string `json:"contentType"`
	SHA256      string `json:"sha256"`
	IPFSCID     string `json:"ipfsCid"`
	StorageMode string `json:"storageMode"` // ipfs | local_fallback
	PreviewURL  string `json:"previewUrl"`
	GatewayURL  string `json:"gatewayUrl,omitempty"`
}

// Client IPFS Kubo 客户端（带本地内容寻址兜底）
type Client struct {
	apiURL         string
	gatewayURL     string
	localUploadDir string
	httpClient     *http.Client
}

func NewClient(apiURL, gatewayURL, localUploadDir string) *Client {
	_ = os.MkdirAll(localUploadDir, 0o755)
	return &Client{
		apiURL:         strings.TrimRight(apiURL, "/"),
		gatewayURL:     strings.TrimRight(gatewayURL, "/"),
		localUploadDir: localUploadDir,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// Ping 检查 IPFS 节点连通状态
func (c *Client) Ping() (bool, string) {
	resp, err := c.httpClient.Post(c.apiURL+"/api/v0/version", "", nil)
	if err != nil {
		return false, err.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Version string `json:"Version"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&payload)
	return true, payload.Version
}

// Upload 上传字节流到 IPFS 并计算 SHA-256
func (c *Client) Upload(fileName, contentType string, data []byte) (*UploadResult, error) {
	sum := sha256.Sum256(data)
	hashHex := hex.EncodeToString(sum[:])

	if contentType == "" {
		contentType = http.DetectContentType(data)
	}

	// 尝试写入本地 IPFS 节点
	cid, err := c.addToIPFS(fileName, data)
	if err == nil && cid != "" {
		// 本地缓存一份以提升预览稳定性
		_ = os.WriteFile(filepath.Join(c.localUploadDir, cid), data, 0o644)
		return &UploadResult{
			FileName:    fileName,
			Size:        int64(len(data)),
			ContentType: contentType,
			SHA256:      hashHex,
			IPFSCID:     cid,
			StorageMode: "ipfs",
			PreviewURL:  fmt.Sprintf("/api/v1/files/ipfs/%s", cid),
			GatewayURL:  fmt.Sprintf("%s/ipfs/%s", c.gatewayURL, cid),
		}, nil
	}

	// IPFS 离线时优雅降级为本地内容寻址存储
	fallbackID := "local-" + hashHex[:32]
	if writeErr := os.WriteFile(filepath.Join(c.localUploadDir, fallbackID), data, 0o644); writeErr != nil {
		return nil, fmt.Errorf("IPFS 上传失败(%v)且本地回退存储失败: %w", err, writeErr)
	}
	return &UploadResult{
		FileName:    fileName,
		Size:        int64(len(data)),
		ContentType: contentType,
		SHA256:      hashHex,
		IPFSCID:     fallbackID,
		StorageMode: "local_fallback",
		PreviewURL:  fmt.Sprintf("/api/v1/files/ipfs/%s", fallbackID),
	}, nil
}

func (c *Client) addToIPFS(fileName string, data []byte) (string, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(data); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}

	req, err := http.NewRequest(http.MethodPost, c.apiURL+"/api/v0/add?pin=true&cid-version=1", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("IPFS add status %d: %s", resp.StatusCode, string(raw))
	}

	var result struct {
		Hash string `json:"Hash"`
		Name string `json:"Name"`
		Size string `json:"Size"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	return result.Hash, nil
}

// Get 获取 IPFS 或本地回退文件
func (c *Client) Get(cid string) ([]byte, string, error) {
	// 防止路径穿越
	cleanCID := filepath.Base(cid)
	if cleanCID == "" || cleanCID == "." || cleanCID == ".." || strings.Contains(cid, "/") {
		return nil, "", fmt.Errorf("无效的 CID")
	}

	// 优先从 IPFS 节点拉取（非 local- 前缀）
	if !strings.HasPrefix(cleanCID, "local-") {
		req, err := http.NewRequest(http.MethodPost, c.apiURL+"/api/v0/cat?arg="+cleanCID, nil)
		if err == nil {
			resp, err := c.httpClient.Do(req)
			if err == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					data, readErr := io.ReadAll(resp.Body)
					if readErr == nil {
						return data, http.DetectContentType(data), nil
					}
				}
			}
		}
	}

	// 回退读取本地缓存/存储
	localPath := filepath.Join(c.localUploadDir, cleanCID)
	data, err := os.ReadFile(localPath)
	if err != nil {
		return nil, "", fmt.Errorf("未找到文件 %s: %w", cleanCID, err)
	}
	return data, http.DetectContentType(data), nil
}

// ComputeSHA256 计算字节流 SHA-256 哈希
func ComputeSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
