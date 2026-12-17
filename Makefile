.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1244-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1244 demo
grafico:
	./bin/ara1244 grafico assets/grafico.svg
serve:
	./bin/ara1244 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1244 grafico /tmp/ara1244-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1244-grafico-check.svg
	./bin/ara1244 demo > /dev/null
	./bin/ara1244 simulate exemplo/cenarios.json > /dev/null
clean:
	rm -f bin/.ara1244-bin
