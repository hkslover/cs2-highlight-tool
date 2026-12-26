package app

import (
	"os"
	"testing"
)

func TestGameInfoRecoveryProtectsLastGoodCopy(t *testing.T) {
	for _, tc := range []struct {
		name, live           string
		badBackup, wantError bool
	}{
		{"empty", "", false, false},
		{"truncated", "FileSystem\n{\n\tSearchPaths\n\t{\n\t\tGame\tcsgo\n", false, false},
		{"truncated after injection", "FileSystem\n{\n\tSearchPaths\n\t{\n\t\tGame\tcsgo/plugin\n\t\tGame\tcsgo\n", false, false},
		{"unknown", "custom replacement", false, true},
		{"broken backup", "", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupProducePluginTestEnvironment(t)
			backup := env.gameInfoPath + produceGameInfoBackupSuffix
			original := env.originalGameInfo
			if tc.badBackup {
				original = "FileSystem\n{"
			}
			if err := os.WriteFile(backup, []byte(original), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(env.gameInfoPath, []byte(tc.live), 0644); err != nil {
				t.Fatal(err)
			}
			a := newTestApp(t, env.exeDir)
			err := a.recoverStaleGameInfoBackup(env.gameInfoPath)
			if (err != nil) != tc.wantError {
				t.Fatalf("recovery: %v", err)
			}
			if tc.wantError {
				if readFileString(t, backup) != original || readFileString(t, env.gameInfoPath) != tc.live {
					t.Fatal("recovery changed ambiguous files")
				}
			} else {
				if readFileString(t, env.gameInfoPath) != original {
					t.Fatal("backup not restored")
				}
				if _, err := os.Stat(backup); !os.IsNotExist(err) {
					t.Fatalf("backup cleanup: %v", err)
				}
			}
		})
	}
}

func TestGameInfoRestoreRetainsInvalidBackupForRetry(t *testing.T) {
	env := setupProducePluginTestEnvironment(t)
	a := newTestApp(t, env.exeDir)
	if err := a.prepareGameInfoForProduce(); err != nil {
		t.Fatal(err)
	}
	backup := env.gameInfoPath + produceGameInfoBackupSuffix
	live := readFileString(t, env.gameInfoPath)
	if err := os.WriteFile(backup, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := a.forceRestoreGameInfoForProduce(); err == nil {
		t.Fatal("expected invalid backup error")
	}
	if readFileString(t, env.gameInfoPath) != live {
		t.Fatal("overwrote live file")
	}
	if err := os.WriteFile(backup, []byte(env.originalGameInfo), 0644); err != nil {
		t.Fatal(err)
	}
	if err := a.forceRestoreGameInfoForProduce(); err != nil {
		t.Fatal(err)
	}
	if readFileString(t, env.gameInfoPath) != env.originalGameInfo {
		t.Fatal("retry did not restore original")
	}
}
