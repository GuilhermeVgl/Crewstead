package calls

import "testing"

func TestFromEnvRequiresCompleteConfiguration(t *testing.T) {
	for _, key := range []string{"LIVEKIT_URL", "LIVEKIT_API_URL", "LIVEKIT_API_KEY", "LIVEKIT_API_SECRET"} {
		t.Setenv(key, "")
	}
	if config, err := FromEnv(); err != nil || config != (Config{}) {
		t.Fatalf("disabled calls: %+v, %v", config, err)
	}
	t.Setenv("LIVEKIT_URL", "wss://media.example.test")
	if _, err := FromEnv(); err == nil {
		t.Fatal("partial configuration must fail")
	}
	t.Setenv("LIVEKIT_API_URL", "https://media.example.test")
	t.Setenv("LIVEKIT_API_KEY", "test-id")
	t.Setenv("LIVEKIT_API_SECRET", "synthetic-secret")
	config, err := FromEnv()
	if err != nil || config.APIKey != "test-id" || config.URL != "wss://media.example.test" {
		t.Fatalf("complete configuration: %+v, %v", config, err)
	}
}
