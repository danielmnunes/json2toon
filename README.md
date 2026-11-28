# Converter JSON em TOON

## Compilar com Go 1.27.4

Use Go 1.27.4. No diretório do `go.mod`, gere o binário.

	go build -o json2toon .

## Ler um arquivo ou a entrada padrão

Leia um arquivo.

	./json2toon dados.json

Leia a entrada padrão.

	./json2toon < dados.json

Grave o TOON em um arquivo com `-o`.

	./json2toon -o saida.toon dados.json

Sem `-o`, o programa escreve na saída padrão.

## Escolher o delimitador

Passe um destes valores em `-delimiter`.

- Com `comma`, o programa separa os campos por vírgula. Este é o padrão.
- Com `tab`, o programa separa os campos por tabulação.
- Com `pipe`, o programa separa os campos por `|`.

## Exemplo

As linhas aninhadas usam 2 espaços, o padrão de `-indent`.

Entrada JSON.

	[{"nome":"Ada","id":1},{"nome":"Bob","id":2}]

Saída TOON.

	[2]{nome,id}:
	  Ada,1
	  Bob,2
