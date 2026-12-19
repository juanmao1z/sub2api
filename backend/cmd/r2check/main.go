// Command r2check fetches the latest scheduled database dump via the normal
// application backup service. It never starts the scheduler or restores a DB.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type settings struct {
	service.SettingRepository
	cfg *config.Config
}

// Limit this diagnostic process to two configuration records. Use the
// application's DB client settings, with read-only transactions enforced.
func (s settings) GetValue(ctx context.Context, key string) (string, error) {
	if key != "backup_records" && key != "backup_s3_config" {
		return "", errors.New("unexpected setting")
	}
	db := s.cfg.Database
	cmd := exec.CommandContext(ctx, "psql", "-XqAtw", "-h", db.Host, "-p", strconv.Itoa(db.Port), "-U", db.User, "-d", db.DBName, "-v", "ON_ERROR_STOP=1", "-c", "select value from settings where key='"+key+"'")
	cmd.Env = append(os.Environ(), "PGPASSWORD="+db.Password, "PGOPTIONS=-c default_transaction_read_only=on -c statement_timeout=5000")
	b, err := cmd.Output()
	return strings.TrimSpace(string(b)), err
}

func check(ok bool, step string) {
	if !ok {
		panic(step)
	}
}

func main() {
	defer func() {
		if e := recover(); e != nil {
			if step, ok := e.(string); ok && strings.HasPrefix(step, "check:") {
				fmt.Fprintln(os.Stderr, step)
			} else {
				fmt.Fprintln(os.Stderr, "backup validation aborted")
			}
			os.Exit(1)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	defer cancel()
	cfg, err := config.Load()
	check(err == nil, "check:configuration")
	r := settings{cfg: cfg}
	raw, err := r.GetValue(ctx, "backup_records")
	check(err == nil, "check:backup history")
	var records []struct {
		ID      string    `json:"id"`
		Started time.Time `json:"started_at"`
		Status  string    `json:"status"`
		Trigger string    `json:"triggered_by"`
		Size    int64     `json:"size_bytes"`
	}
	check(json.Unmarshal([]byte(raw), &records) == nil, "check:history format")
	sort.Slice(records, func(i, j int) bool { return records[i].Started.After(records[j].Started) })
	for _, rec := range records {
		if rec.Trigger != "scheduled" {
			continue
		}
		check(rec.Status == "completed" && rec.Size > 0 && rec.Size < 5<<30 && time.Since(rec.Started) < 30*time.Hour && !rec.Started.After(time.Now()), "check:fresh scheduled backup")
		enc, err := repository.NewAESEncryptor(cfg)
		check(err == nil, "check:storage provider")
		svc := service.NewBackupService(r, cfg, enc, repository.NewS3BackupStoreFactory(), nil)
		dl, err := svc.GetBackupDownloadURL(ctx, rec.ID)
		check(err == nil, "check:service download")
		links := []string{dl.URL}
		if len(dl.Parts) > 0 {
			links = nil
			for _, p := range dl.Parts {
				links = append(links, p.URL)
			}
		}
		f, err := os.CreateTemp("/tmp", "verified-r2-*.gz")
		check(err == nil, "check:temporary file")
		done := false
		defer func() {
			f.Close()
			if !done {
				os.Remove(f.Name())
			}
		}()
		client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		remain := rec.Size
		for _, link := range links {
			u, err := url.Parse(link)
			check(err == nil && u.Scheme == "https" && u.User == nil && strings.HasSuffix(strings.ToLower(u.Hostname()), ".r2.cloudflarestorage.com"), "check:R2 destination")
			req, err := http.NewRequestWithContext(ctx, "GET", link, nil)
			check(err == nil, "check:request")
			req.Header.Set("Accept-Encoding", "identity")
			resp, err := client.Do(req)
			check(err == nil, "check:R2 network")
			if resp.StatusCode != 200 {
				resp.Body.Close()
				check(false, "check:R2 status "+strconv.Itoa(resp.StatusCode))
			}
			n, err := io.Copy(f, io.LimitReader(resp.Body, remain+1))
			resp.Body.Close()
			check(err == nil && n > 0 && n <= remain, "check:stream")
			remain -= n
		}
		check(remain == 0 && f.Close() == nil, "check:byte count")
		done = true
		fmt.Println("R2_VERIFIED", f.Name(), rec.Size, rec.Started.Format(time.RFC3339))
		return
	}
	check(false, "check:no scheduled archive")
}
