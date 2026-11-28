package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/toon-format/toon-go"
)

const usage = `Uso: json2toon [-o arquivo] [-delimiter comma|tab|pipe] [-indent N] [arquivo]

Lê um valor JSON e escreve TOON.
Sem arquivo, lê a entrada padrão.
Sem -o, escreve na saída padrão.
O delimitador padrão é comma.
O valor padrão de -indent é 2.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

type request struct {
	opts    Options
	outPath string
	inPath  string
}

func run(args []string, in io.Reader, stdout, stderr io.Writer) int {
	req, help, errMsg := parseCLI(args)
	if help {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if errMsg != "" {
		fmt.Fprintln(stderr, errMsg)
		return 1
	}

	src, errMsg := readInput(req.inPath, in)
	if errMsg != "" {
		fmt.Fprintln(stderr, errMsg)
		return 1
	}
	out, err := Convert(src, req.opts)
	if err != nil {
		fmt.Fprintln(stderr, err.Error())
		return 1
	}
	if req.outPath == "" {
		if _, err := stdout.Write(out); err != nil {
			fmt.Fprintln(stderr, "Não foi possível escrever a saída.")
			return 1
		}
		return 0
	}
	if err := os.WriteFile(req.outPath, out, 0o644); err != nil {
		fmt.Fprintf(stderr, "Não foi possível escrever %s.\n", req.outPath)
		return 1
	}
	return 0
}

func parseCLI(args []string) (request, bool, string) {
	req := request{opts: Options{Delimiter: toon.DelimiterComma, Indent: 2}}
	var files []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			files = append(files, args[i+1:]...)
			break
		}
		name, val, hasVal, isFlag := splitOpt(arg)
		if !isFlag {
			files = append(files, arg)
			continue
		}
		if name == "h" || name == "help" {
			return req, true, ""
		}
		switch name {
		case "o", "delimiter", "indent":
		default:
			return req, false, "Opção desconhecida: " + arg + "."
		}
		if !hasVal {
			if i+1 >= len(args) {
				return req, false, "Faltou o valor de -" + name + "."
			}
			i++
			val = args[i]
		}
		if val == "" {
			return req, false, "Faltou o valor de -" + name + "."
		}
		switch name {
		case "o":
			req.outPath = val
		case "delimiter":
			d, ok := delimiterByName(val)
			if !ok {
				return req, false, "Delimitador desconhecido. Use comma, tab ou pipe."
			}
			req.opts.Delimiter = d
		case "indent":
			n, err := strconv.Atoi(val)
			if err != nil {
				return req, false, "O valor de -indent é inválido."
			}
			if n < 1 {
				return req, false, "O valor de -indent deve ser pelo menos 1."
			}
			req.opts.Indent = n
		}
	}
	switch len(files) {
	case 0:
	case 1:
		req.inPath = files[0]
	default:
		return req, false, "Informe apenas um arquivo."
	}
	return req, false, ""
}

func splitOpt(arg string) (name, val string, hasVal, isFlag bool) {
	if arg == "-" || !strings.HasPrefix(arg, "-") {
		return "", "", false, false
	}
	body := strings.TrimLeft(arg, "-")
	if body == "" {
		return "", "", false, true
	}
	if eq := strings.IndexByte(body, '='); eq >= 0 {
		name = body[:eq]
		if name == "" {
			return "", "", false, true
		}
		return name, body[eq+1:], true, true
	}
	return body, "", false, true
}

func delimiterByName(name string) (toon.Delimiter, bool) {
	switch name {
	case "comma":
		return toon.DelimiterComma, true
	case "tab":
		return toon.DelimiterTab, true
	case "pipe":
		return toon.DelimiterPipe, true
	default:
		return 0, false
	}
}

func readInput(path string, in io.Reader) ([]byte, string) {
	if path == "" {
		src, err := io.ReadAll(in)
		if err != nil {
			return nil, "Não foi possível ler a entrada."
		}
		return src, ""
	}
	src, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "Arquivo não encontrado: " + path + "."
		}
		return nil, "Não foi possível ler " + path + "."
	}
	return src, ""
}
