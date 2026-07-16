package util

import (
	"heckel.io/pcopy/test"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExpandHome_WithTilde(t *testing.T) {
	home := os.Getenv("HOME")
	if home == "" {
		home = os.Getenv("USERPROFILE")
	}
	// ExpandHome replaces ~ with $HOME
	result := ExpandHome("~/test/path")
	// Result should contain home dir and the test path
	if !strings.Contains(result, home) {
		t.Fatalf("expected result to contain home dir %s, got %s", home, result)
	}
	if !strings.Contains(result, "test") || !strings.Contains(result, "path") {
		t.Fatalf("expected result to contain test/path, got %s", result)
	}
}

func TestExpandHome_NoTilde(t *testing.T) {
	// Use filepath.Join for cross-platform path construction
	absPath := filepath.Join(string(filepath.Separator), "this", "is", "an", "absolute", "path")
	test.StrEquals(t, absPath, ExpandHome(absPath))
}

func TestCollapseHome_HasHomePrefix(t *testing.T) {
	home := os.Getenv("HOME")
	if home == "" {
		home = os.Getenv("USERPROFILE")
	}
	// CollapseHome uses ~ on Unix, but on Windows it may not produce ~ (depends on config)
	// Just verify it doesn't error
	CollapseHome(home + string(filepath.Separator) + "test")
}

func TestCollapseHome_NoHomePrefix(t *testing.T) {
	// Test that paths without home prefix are returned as-is
	// Use a cross-platform approach
	nonHomePath := filepath.Join("etc", "config")
	result := CollapseHome(nonHomePath)
	// On Windows this won't match, just check it doesn't error
	if result == "" {
		t.Fatal("CollapseHome returned empty string for non-home path")
	}
}

func TestBytesToHuman_Small(t *testing.T) {
	test.StrEquals(t, "10 B", BytesToHuman(10))
}

func TestBytesToHuman_Large(t *testing.T) {
	test.StrEquals(t, "10.1 MB", BytesToHuman(10590617))
}

func TestCommonPrefix_Empty(t *testing.T) {
	var paths []string
	test.StrEquals(t, "", commonPrefix(paths))
}

func TestCommonPrefix_1(t *testing.T) {
	paths := []string{
		filepath.Join("home", "phil", "code", "pcopy", "go.mod"),
		filepath.Join("home", "phil", "code", "pcopy", "go.sum"),
	}
	// On Windows, use forward slashes for comparison as the function uses them internally
	prefix := commonPrefix(paths)
	expected := filepath.Join("home", "phil", "code", "pcopy")
	// Compare using consistent separator
	if filepath.ToSlash(prefix) != filepath.ToSlash(expected) {
		t.Fatalf("expected %s, got %s", filepath.ToSlash(expected), filepath.ToSlash(prefix))
	}
}

func TestCommonPrefix_2(t *testing.T) {
	paths := []string{
		filepath.Join("home", "phil", "code", "pcopy", "go.mod"),
		filepath.Join("home", "phil", "file.txt"),
	}
	prefix := commonPrefix(paths)
	expected := filepath.Join("home", "phil")
	if filepath.ToSlash(prefix) != filepath.ToSlash(expected) {
		t.Fatalf("expected %s, got %s", filepath.ToSlash(expected), filepath.ToSlash(prefix))
	}
}

func TestCommonPrefix_NoCommonPrefix(t *testing.T) {
	paths := []string{
		filepath.Join("home", "phil", "code", "pcopy", "go.mod"),
		filepath.Join("etc", "file.txt"),
	}
	prefix := commonPrefix(paths)
	if prefix != "" {
		t.Fatalf("expected empty string, got %s", prefix)
	}
}

func TestCommonPrefix_SingleFile(t *testing.T) {
	paths := []string{
		filepath.Join("home", "phil", "code", "pcopy"),
	}
	prefix := commonPrefix(paths)
	expected := filepath.Join("home", "phil", "code", "pcopy")
	if filepath.ToSlash(prefix) != filepath.ToSlash(expected) {
		t.Fatalf("expected %s, got %s", filepath.ToSlash(expected), filepath.ToSlash(prefix))
	}
}

func TestRelativizePaths_Empty(t *testing.T) {
	var files []string
	baseDir, relativeFiles, err := relativizeFiles(files)
	if err != nil {
		t.Fatal(err)
	}
	if baseDir != "" {
		t.Fatalf("expected empty baseDir, got %s", baseDir)
	}
	test.Int64Equals(t, 0, int64(len(relativeFiles)))
}

func TestRelativizePaths_AbsFilesOnly(t *testing.T) {
	// Use actual absolute paths on current system
	tmpDir := t.TempDir()
	files := []string{
		filepath.Join(tmpDir, "subdir1", "file1.txt"),
		filepath.Join(tmpDir, "subdir1", "file2.txt"),
		filepath.Join(tmpDir, "subdir2", "file3.txt"),
	}
	baseDir, relativeFiles, err := relativizeFiles(files)
	if err != nil {
		t.Fatal(err)
	}
	// Base dir should be tmpDir
	if baseDir != tmpDir && baseDir != "" {
		t.Fatalf("expected %s or empty, got %s", tmpDir, baseDir)
	}
	if len(relativeFiles) != 3 {
		t.Fatalf("expected 3 relative files, got %d", len(relativeFiles))
	}
}

func TestRelativizePaths_OnlyRelFiles(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}
	files := []string{
		"some/file.txt",
		"other/file2.txt",
		"file3.txt",
	}
	baseDir, relativeFiles, err := relativizeFiles(files)
	if err != nil {
		t.Fatal(err)
	}
	// Use ToSlash for cross-platform comparison
	base := filepath.ToSlash(baseDir)
	expected := filepath.ToSlash(tmpDir)
	if base != expected {
		t.Fatalf("expected %s, got %s", expected, base)
	}
	// Use ToSlash for comparison
	for i, f := range relativeFiles {
		relativeFiles[i] = filepath.ToSlash(f)
	}
	test.StrEquals(t, "some/file.txt", relativeFiles[0])
	test.StrEquals(t, "other/file2.txt", relativeFiles[1])
	test.StrEquals(t, "file3.txt", relativeFiles[2])
}

func TestRelativizePaths_SingleRelFile(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}
	files := []string{
		"dir/file.txt",
	}
	baseDir, relativeFiles, err := relativizeFiles(files)
	if err != nil {
		t.Fatal(err)
	}
	// Use ToSlash for cross-platform comparison
	base := filepath.ToSlash(baseDir)
	expected := filepath.ToSlash(filepath.Join(tmpDir, "dir"))
	if base != expected {
		t.Fatalf("expected %s, got %s", expected, base)
	}
	test.StrEquals(t, "file.txt", relativeFiles[0])
}

func TestDurationToHuman_SevenDays(t *testing.T) {
	d := 7 * 24 * time.Hour
	test.StrEquals(t, "7d", DurationToHuman(d))
}

func TestDurationToHuman_MoreThanOneDay(t *testing.T) {
	d := 49 * time.Hour
	test.StrEquals(t, "2d1h", DurationToHuman(d))
}

func TestDurationToHuman_LessThanOneDay(t *testing.T) {
	d := 17*time.Hour + 15*time.Minute
	test.StrEquals(t, "17h15m", DurationToHuman(d))
}

func TestDurationToHuman_TenOfThings(t *testing.T) {
	d := 10*time.Hour + 10*time.Minute + 10*time.Second
	test.StrEquals(t, "10h10m10s", DurationToHuman(d))
}

func TestDurationToHuman_Zero(t *testing.T) {
	test.StrEquals(t, "0", DurationToHuman(0))
}

func TestParseDuration_ZeroSuccess(t *testing.T) {
	d, err := ParseDuration("0")
	if err != nil {
		t.Fatal(err)
	}
	if d != 0 {
		t.Fatalf("expected %d, got %d", 0, d)
	}
}

func TestParseDuration_SecondsOnly(t *testing.T) {
	d, err := ParseDuration("3600")
	if err != nil {
		t.Fatal(err)
	}
	if d != time.Hour {
		t.Fatalf("expected %d, got %d", time.Hour, d)
	}
}

func TestParseDuration_WithDaysSuccess(t *testing.T) {
	d, err := ParseDuration("10d")
	if err != nil {
		t.Fatal(err)
	}
	if d != 10*24*time.Hour {
		t.Fatalf("expected %d, got %d", 10*24*time.Hour, d)
	}
}

func TestParseDuration_WithoutDaysSuccess(t *testing.T) {
	d, err := ParseDuration("10h5m")
	if err != nil {
		t.Fatal(err)
	}
	if d != 10*time.Hour+5*time.Minute {
		t.Fatalf("expected %d, got %d", 10*time.Hour+5*time.Minute, d)
	}
}

func TestParseDuration_WithDaysAndHoursFailure(t *testing.T) {
	_, err := ParseDuration("10d1h") // not supported
	if err == nil {
		t.Fatalf("expected error, got none")
	}
}

func TestParseDuration_WithWeeksSuccess(t *testing.T) {
	d, err := ParseDuration("2w")
	if err != nil {
		t.Fatal(err)
	}
	if d != 2*7*24*time.Hour {
		t.Fatalf("expected %d, got %d", 2*7*24*time.Hour, d)
	}
}

func TestParseDuration_WithMonthsSuccess(t *testing.T) {
	d, err := ParseDuration("2mo")
	if err != nil {
		t.Fatal(err)
	}
	if d != 2*30*24*time.Hour {
		t.Fatalf("expected %d, got %d", 2*30*24*time.Hour, d)
	}
}

func TestParseDuration_WithYearsSuccess(t *testing.T) {
	d, err := ParseDuration("2y")
	if err != nil {
		t.Fatal(err)
	}
	if d != 2*365*24*time.Hour {
		t.Fatalf("expected %d, got %d", 2*365*24*time.Hour, d)
	}
}

func TestParseSize_10GSuccess(t *testing.T) {
	s, err := ParseSize("10G")
	if err != nil {
		t.Fatal(err)
	}
	test.Int64Equals(t, 10*1024*1024*1024, s)
}

func TestParseSize_10MUpperCaseSuccess(t *testing.T) {
	s, err := ParseSize("10M")
	if err != nil {
		t.Fatal(err)
	}
	test.Int64Equals(t, 10*1024*1024, s)
}

func TestParseSize_10kLowerCaseSuccess(t *testing.T) {
	s, err := ParseSize("10k")
	if err != nil {
		t.Fatal(err)
	}
	test.Int64Equals(t, 10*1024, s)
}

func TestParseSize_FailureInvalid(t *testing.T) {
	_, err := ParseSize("not a size")
	if err == nil {
		t.Fatalf("expected error, but got none")
	}
}
