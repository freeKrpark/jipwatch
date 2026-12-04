// Package runlog는 프로그램의 모든 출력을 로그 파일로 돌린다.
//
// 작업 스케줄러가 창 없이(-H=windowsgui) 실행하면 화면이 없어서 출력이 사라진다.
// 그래서 fmt.Print, log, 패닉까지 전부 파일에 쓴다.
package runlog

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"
)

// Setup은 path가 비어 있으면 아무것도 하지 않는다 (터미널에서 직접 실행할 때).
func Setup(path string) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	os.Stdout = f
	os.Stderr = f
	log.SetOutput(f)
	_ = debug.SetCrashOutput(f, debug.CrashOptions{}) // 패닉으로 죽어도 이유가 남게
	fmt.Fprintf(f, "\n==== %s 시작 ====\n", time.Now().Format("2006-01-02 15:04:05"))
	return nil
}
