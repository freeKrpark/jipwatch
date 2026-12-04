package runlog

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

func TestSetup(t *testing.T) {
	if err := Setup(""); err != nil {
		t.Fatal("빈 경로는 아무것도 안 한다")
	}
	stdout, stderr := os.Stdout, os.Stderr
	defer func() {
		// Windows는 열린 파일을 못 지운다: 임시 폴더 정리 전에 닫는다
		f := os.Stdout
		os.Stdout, os.Stderr = stdout, stderr
		log.SetOutput(stderr)
		_ = debug.SetCrashOutput(nil, debug.CrashOptions{})
		f.Close()
	}()

	path := filepath.Join(t.TempDir(), "logs", "x.log") // 폴더가 없어도 만든다
	if err := Setup(path); err != nil {
		t.Fatal(err)
	}
	fmt.Println("화면 대신 파일로")
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), "시작 ====") || !strings.Contains(string(b), "화면 대신 파일로") {
		t.Errorf("로그 파일: %s", b)
	}
}
