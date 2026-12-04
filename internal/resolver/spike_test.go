package resolver_test

import (
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

type fillVersionResp struct {
	Builds []int `json:"builds"`
}

type fillBuildResp struct {
	ID        int    `json:"id"`
	Channel   string `json:"channel"`
	Downloads map[string]struct {
		Name      string `json:"name"`
		URL       string `json:"url"`
		Checksums struct {
			SHA256 string `json:"sha256"`
		} `json:"checksums"`
	} `json:"downloads"`
}

type modrinthVersion struct {
	ID            string `json:"id"`
	VersionNumber string `json:"version_number"`
	Files         []struct {
		Hashes struct {
			SHA512 string `json:"sha512"`
			SHA1   string `json:"sha1"`
		} `json:"hashes"`
		URL      string `json:"url"`
		Filename string `json:"filename"`
		Primary  bool   `json:"primary"`
	} `json:"files"`
}

func TestSpikePaperMCAndModrinth(t *testing.T) {
	if os.Getenv("CRAFTPOD_RUN_SPIKES") != "1" {
		t.Skip("set CRAFTPOD_RUN_SPIKES=1 to run live API spike tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	httpClient := &http.Client{Timeout: 20 * time.Second}
	userAgent := "craftpod-spike/0.1 (https://github.com/estellez/craftpod)"

	// 1. Fetch PaperMC 1.21.1 builds from Fill v3 API
	verURL := "https://fill.papermc.io/v3/projects/paper/versions/1.21.1"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, verURL, nil)
	if err != nil {
		t.Fatalf("build paper version request: %v", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("fetch papermc version metadata: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("papermc version unexpected status: %s", resp.Status)
	}

	var verData fillVersionResp
	if err := json.NewDecoder(resp.Body).Decode(&verData); err != nil {
		t.Fatalf("decode papermc version json: %v", err)
	}
	if len(verData.Builds) == 0 {
		t.Fatalf("no paper builds returned for 1.21.1")
	}

	// Pick highest build number regardless of array ordering
	latestBuild := verData.Builds[0]
	for _, b := range verData.Builds {
		if b > latestBuild {
			latestBuild = b
		}
	}

	buildURL := fmt.Sprintf("https://fill.papermc.io/v3/projects/paper/versions/1.21.1/builds/%d", latestBuild)
	bReq, err := http.NewRequestWithContext(ctx, http.MethodGet, buildURL, nil)
	if err != nil {
		t.Fatalf("build paper build request: %v", err)
	}
	bReq.Header.Set("User-Agent", userAgent)

	bResp, err := httpClient.Do(bReq)
	if err != nil {
		t.Fatalf("fetch papermc build metadata: %v", err)
	}
	defer bResp.Body.Close()
	if bResp.StatusCode != http.StatusOK {
		t.Fatalf("papermc build unexpected status: %s", bResp.Status)
	}

	var buildData fillBuildResp
	if err := json.NewDecoder(bResp.Body).Decode(&buildData); err != nil {
		t.Fatalf("decode papermc build json: %v", err)
	}

	dl, ok := buildData.Downloads["server:default"]
	if !ok {
		t.Fatalf("papermc build %d missing downloads[\"server:default\"]", latestBuild)
	}
	paperHash := "sha256:" + dl.Checksums.SHA256
	if len(dl.Checksums.SHA256) != sha256.Size*2 {
		t.Fatalf("invalid paper sha256 length: %q", paperHash)
	}
	t.Logf("PaperMC Fill v3 1.21.1 latest build=%d channel=%s file=%s url=%s hash=%s",
		buildData.ID, buildData.Channel, dl.Name, dl.URL, paperHash)

	// 2. Fetch Modrinth version metadata for "chunky" (paper, 1.21.1) and verify SHA-512 of downloaded JAR
	params := url.Values{}
	params.Set("loaders", `["paper"]`)
	params.Set("game_versions", `["1.21.1"]`)
	modrinthURL := "https://api.modrinth.com/v2/project/chunky/version?" + params.Encode()

	mReq, err := http.NewRequestWithContext(ctx, http.MethodGet, modrinthURL, nil)
	if err != nil {
		t.Fatalf("build modrinth request: %v", err)
	}
	mReq.Header.Set("User-Agent", userAgent)

	mResp, err := httpClient.Do(mReq)
	if err != nil {
		t.Fatalf("fetch modrinth metadata: %v", err)
	}
	defer mResp.Body.Close()
	if mResp.StatusCode != http.StatusOK {
		t.Fatalf("modrinth unexpected status: %s", mResp.Status)
	}

	var versions []modrinthVersion
	if err := json.NewDecoder(mResp.Body).Decode(&versions); err != nil {
		t.Fatalf("decode modrinth json: %v", err)
	}
	if len(versions) == 0 || len(versions[0].Files) == 0 {
		t.Fatalf("no modrinth versions/files returned for chunky")
	}

	chosen := versions[0].Files[0]
	for _, f := range versions[0].Files {
		if f.Primary {
			chosen = f
			break
		}
	}
	if len(chosen.Hashes.SHA512) != sha512.Size*2 {
		t.Fatalf("invalid modrinth sha512: %q", chosen.Hashes.SHA512)
	}
	unifiedHash := "sha512:" + chosen.Hashes.SHA512
	t.Logf("Modrinth chunky version=%s file=%s hash=%s",
		versions[0].VersionNumber, chosen.Filename, unifiedHash)

	// Verify actual downloaded bytes against sha512
	dlReq, err := http.NewRequestWithContext(ctx, http.MethodGet, chosen.URL, nil)
	if err != nil {
		t.Fatalf("build download request: %v", err)
	}
	dlReq.Header.Set("User-Agent", userAgent)
	dlResp, err := httpClient.Do(dlReq)
	if err != nil {
		t.Fatalf("download modrinth jar: %v", err)
	}
	defer dlResp.Body.Close()
	if dlResp.StatusCode != http.StatusOK {
		t.Fatalf("download status: %s", dlResp.Status)
	}

	hasher := sha512.New()
	written, err := io.Copy(hasher, dlResp.Body)
	if err != nil {
		t.Fatalf("hash downloaded stream: %v", err)
	}
	actual := "sha512:" + hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(actual, unifiedHash) {
		t.Fatalf("hash mismatch: got %s want %s", actual, unifiedHash)
	}
	t.Logf("Verified %s (%d bytes): %s", chosen.Filename, written, actual[:24]+"...")
}
