.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara549-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara549 demo

grafico:
	./bin/ara549 grafico assets/grafico.svg

serve:
	./bin/ara549 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara549 grafico /tmp/ara549-grafico-check.svg
	diff assets/grafico.svg /tmp/ara549-grafico-check.svg
	./bin/ara549 demo > /dev/null
	./bin/ara549 resumo exemplo/caixa.csv > /dev/null

clean:
	rm -f bin/.ara549-bin
