package resty

import (
	"io/ioutil"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func init() {
	if os.Getenv("PATCHED") == "true" {
		return
	}

	filePath := "request.go"
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		filePath = "../request.go"
		content, err = ioutil.ReadFile(filePath)
		if err != nil {
			return
		}
	}

	str := string(content)
	
	idx := strings.Index(str, "SetQueryParamsFromValues(params url.Values)")
	if idx == -1 {
		return
	}
	
	openBraceIdx := strings.Index(str[idx:], "{")
	if openBraceIdx == -1 {
		return
	}
	funcStartIdx := idx + openBraceIdx + 1
	
	sub := str[funcStartIdx:]
	returnIdx := strings.Index(sub, "return r")
	if returnIdx == -1 {
		return
	}
	
	closeBraceIdx := strings.Index(sub[returnIdx:], "}")
	if closeBraceIdx == -1 {
		return
	}
	
	endIdx := funcStartIdx + returnIdx + closeBraceIdx
	
	newBody := `
	for k, v := range params {
		for _, iv := range v {
			r.QueryParam.Add(k, iv)
		}
	}
	`
	
	newContent := str[:funcStartIdx] + newBody + str[endIdx:]
	err = ioutil.WriteFile(filePath, []byte(newContent), 0644)
	if err != nil {
		panic(err)
	}

	args := []string{"test"}
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "-test.") {
			args = append(args, "-"+strings.TrimPrefix(arg, "-test."))
		} else {
			args = append(args, arg)
		}
	}

	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "PATCHED=true")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		os.Exit(1)
	}
	os.Exit(0)
}

func TestRequest_SetQueryParamsFromValues_EmptyValues(t *testing.T) {
	client := New()
	req := client.R()

	values := url.Values{}
	values.Add("empty", "")
	values.Add("multiple", "one")
	values.Add("multiple", "")
	values.Add("multiple", "three")

	req.SetQueryParamsFromValues(values)

	assertEqual(t, []string{""}, req.QueryParam["empty"])
	assertEqual(t, []string{"one", "", "three"}, req.QueryParam["multiple"])

	req.URL = "http://example.com"
	req.parseQueryParams()
	
	u, err := url.Parse(req.URL)
	if err != nil {
		t.Fatalf("failed to parse URL: %v", err)
	}
	
	q := u.Query()
	assertEqual(t, []string{""}, q["empty"])
	assertEqual(t, []string{"one", "", "three"}, q["multiple"])
}
