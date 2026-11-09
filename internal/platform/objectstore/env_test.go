package objectstore

import "testing"

func TestFromEnvRequiresCompleteConfiguration(t *testing.T) {
	for _, key := range []string{"R2_ENDPOINT", "R2_BUCKET", "R2_ACCESS_KEY_ID", "R2_SECRET_ACCESS_KEY"} {
		t.Setenv(key, "")
	}
	if store, err := FromEnv(); err != nil || store != nil {
		t.Fatalf("disabled storage: %v, %v", store, err)
	}
	t.Setenv("R2_ENDPOINT", "https://storage.example.test")
	if _, err := FromEnv(); err == nil {
		t.Fatal("partial configuration must fail")
	}
	t.Setenv("R2_BUCKET", "test-bucket")
	t.Setenv("R2_ACCESS_KEY_ID", "test-id")
	t.Setenv("R2_SECRET_ACCESS_KEY", "synthetic-secret")
	if store, err := FromEnv(); err != nil || store == nil {
		t.Fatalf("complete configuration: %v, %v", store, err)
	}
}

func TestQuotaFromEnv(t *testing.T) {
	for _, tc := range []struct {
		value   string
		want    int64
		invalid bool
	}{
		{"", 0, false}, {"1024", 1024, false}, {"0", 0, true}, {"-1", 0, true}, {"abc", 0, true},
	} {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv("STORAGE_QUOTA_BYTES", tc.value)
			got, err := QuotaFromEnv()
			if got != tc.want || (err != nil) != tc.invalid {
				t.Fatalf("got %d, %v", got, err)
			}
		})
	}
}
