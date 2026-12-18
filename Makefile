.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2008-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2008 demo
grafico:
	./bin/ara2008 grafico assets/grafico.svg
serve:
	./bin/ara2008 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2008 grafico /tmp/ara2008-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2008-grafico-check.svg
	./bin/ara2008 demo > /dev/null
	./bin/ara2008 plan exemplo/cenario.json > /dev/null
clean:
	rm -rf target __pycache__ tools/__pycache__ bin/.ara2008-bin
