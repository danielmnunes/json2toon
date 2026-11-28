package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toon-format/toon-go"
)

func defaultOpts() Options {
	return Options{Delimiter: toon.DelimiterComma, Indent: 2}
}

func mustConvert(t *testing.T, src string, opts Options) []byte {
	t.Helper()
	got, err := Convert([]byte(src), opts)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	return got
}

func assertTOON(t *testing.T, got []byte, want string) {
	t.Helper()
	if string(got) != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestObjectKeyOrder(t *testing.T) {
	got := mustConvert(t, `{"z":1,"a":2,"m":3}`, defaultOpts())
	assertTOON(t, got, "z: 1\na: 2\nm: 3")
}

func TestTabularArray(t *testing.T) {
	src := `[{"nome":"Ada","id":1},{"nome":"Bob","id":2}]`
	got := mustConvert(t, src, defaultOpts())
	assertTOON(t, got, "[2]{nome,id}:\n  Ada,1\n  Bob,2")
}

func TestLargeIntegerQuoted(t *testing.T) {
	got := mustConvert(t, "9007199254740993", defaultOpts())
	assertTOON(t, got, `"9007199254740993"`)
	got = mustConvert(t, "-9007199254740993", defaultOpts())
	assertTOON(t, got, `"-9007199254740993"`)

	got = mustConvert(t, "9007199254740991", defaultOpts())
	assertTOON(t, got, "9007199254740991")
	got = mustConvert(t, "-9007199254740991", defaultOpts())
	assertTOON(t, got, "-9007199254740991")
}

func TestNumberOnePointZero(t *testing.T) {
	got := mustConvert(t, "1.0", defaultOpts())
	assertTOON(t, got, "1")
}

func TestDelimiterPipe(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-delimiter", "pipe"}, strings.NewReader("[1,2,3]"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr %q", stderr.String())
	}
	assertTOON(t, stdout.Bytes(), "[3|]: 1|2|3")
}

func TestInvalidJSON(t *testing.T) {
	for _, src := range []string{"{", "01", "-01", "1]"} {
		var stdout, stderr bytes.Buffer
		code := run(nil, strings.NewReader(src), &stdout, &stderr)
		if code != 1 {
			t.Fatalf("%q exit %d", src, code)
		}
		if stderr.String() != "JSON inválido.\n" {
			t.Fatalf("%q stderr %q", src, stderr.String())
		}
		if stdout.Len() != 0 {
			t.Fatalf("%q stdout %q", src, stdout.String())
		}
	}
}

func TestStdinAndOutputFile(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "saida.toon")
	var stdout, stderr bytes.Buffer
	in := strings.NewReader("{\"z\":1,\"a\":2}\n")
	code := run([]string{"-o", outPath}, in, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("stdout %q stderr %q", stdout.String(), stderr.String())
	}
	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	assertTOON(t, got, "z: 1\na: 2")
}

func TestDuplicateKeyKeepsFirstPosition(t *testing.T) {
	got := mustConvert(t, `{"z":1,"a":2,"z":3}`, defaultOpts())
	assertTOON(t, got, "z: 3\na: 2")
}

func TestEmptyAndTrailing(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, strings.NewReader(" \n\t"), &stdout, &stderr); code != 1 {
		t.Fatalf("empty exit %d", code)
	}
	if stderr.String() != "Entrada vazia.\n" {
		t.Fatalf("empty stderr %q", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run(nil, strings.NewReader("0 1"), &stdout, &stderr); code != 1 {
		t.Fatalf("trailing exit %d", code)
	}
	if stderr.String() != "Há dados depois do valor JSON.\n" {
		t.Fatalf("trailing stderr %q", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout %q", stdout.String())
	}
}

func TestMissingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "ausente.json")
	var stdout, stderr bytes.Buffer
	code := run([]string{missing}, strings.NewReader("1"), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
	want := "Arquivo não encontrado: " + missing + ".\n"
	if stderr.String() != want {
		t.Fatalf("stderr %q", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout %q", stdout.String())
	}
}

func TestUnknownDelimiterAndIndent(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-delimiter", "ponto"}, strings.NewReader("[1]"), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("delimiter exit %d", code)
	}
	if stderr.String() != "Delimitador desconhecido. Use comma, tab ou pipe.\n" {
		t.Fatalf("stderr %q", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"-indent", "0"}, strings.NewReader("[1]"), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("indent exit %d", code)
	}
	if stderr.String() != "O valor de -indent deve ser pelo menos 1.\n" {
		t.Fatalf("stderr %q", stderr.String())
	}
}

func TestTabDelimiter(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-delimiter", "tab"}, strings.NewReader("[1,2]"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	assertTOON(t, stdout.Bytes(), "[2\t]: 1\t2")
}
