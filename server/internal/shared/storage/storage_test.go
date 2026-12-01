package storage

import "testing"

var _ BlobStorage = (*UpstashStorage)(nil)

func TestUpstashStorage_RequiresToken(t *testing.T) {
	t.Setenv("UPSTASH_BLOB_TOKEN", "")
	if _, err := NewUpstashStorage(""); err == nil {
		t.Error("NewUpstashStorage(\"\") expected error, got nil")
	}
	if _, err := NewUpstashStorageFromEnv(); err == nil {
		t.Error("NewUpstashStorageFromEnv() without env token expected error, got nil")
	}
}
