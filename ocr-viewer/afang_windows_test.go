package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReturnedDraftMustPersist(t *testing.T) {
	now := time.Now()
	var d draftWatch
	for _, step := range []struct {
		second         int
		draft, waiting bool
	}{
		{1, true, false}, {2, false, false}, {7, true, false}, {12, true, false},
		{13, true, true}, {14, true, true}, {15, false, false}, {16, true, false},
	} {
		if result := d.observe(now.Add(time.Duration(step.second)*time.Second), step.draft); result != step.waiting {
			t.Fatalf("at %d got %v", step.second, result)
		}
	}
}

func TestWebAccountFollowsVerifiedSession(t *testing.T) {
	var account, display string
	report := func(u webUpdate) { display = u.email }
	if !sameWebAccount(&account, "", report) || display != "" {
		t.Fatal("guessed an account")
	}
	if !sameWebAccount(&account, "artist@example.com", report) || display != "artist@example.com" {
		t.Fatal("email missing")
	}
	if !sameWebAccount(&account, "ARTIST@example.com", report) || !sameWebAccount(&account, "", report) {
		t.Fatal("transient change")
	}
	if sameWebAccount(&account, "other@example.com", report) || display != "artist@example.com" {
		t.Fatal("switched account")
	}
}

func TestChromeProfileSelection(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	opts := webSettings{Provider: "gemini"}
	dir, options, err := opts.chromeOptions()
	if err != nil {
		t.Fatal(err)
	}
	root, name, err := options.Profile(dir)
	if err != nil || name != "Default" || root != filepath.Join(webFolder(), "Gemini", "chrome-profile") {
		t.Fatal("private Chrome profile", root, name, err)
	}
	if err = os.MkdirAll(afangFolder(), 0o700); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(afangFolder(), "config.json")
	if err = os.WriteFile(config, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	opts.Afang = true
	dir, options, err = opts.chromeOptions()
	if err != nil || dir != filepath.Join(webFolder(), "Afang") || options.UserDataDir != filepath.Join(afangFolder(), "chrome-profile") || options.ProfileDirectory != "Default" {
		t.Fatal("wrong Afang default", options, dir, err)
	}
	if err = os.WriteFile(config, []byte(`{"Browser":{"UserDataDir":"D:/Bridge","ProfileDirectory":"Profile 2"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, options, err = opts.chromeOptions()
	if err != nil || options.UserDataDir != "D:/Bridge" || options.ProfileDirectory != "Profile 2" {
		t.Fatal("wrong custom Afang profile", options, err)
	}
}
