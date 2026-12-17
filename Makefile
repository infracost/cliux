EXAMPLES := confirm select multiselect input date spinner table callout error sections keys fields list steps marks status prototype

.PHONY: test lint examples media

test:
	go test ./...

lint:
	go vet ./...
	$(foreach e,$(EXAMPLES),go vet ./_examples/$(e) &&) true

examples:
	go build -o /dev/null ./_examples/confirm
	go build -o /dev/null ./_examples/select
	go build -o /dev/null ./_examples/multiselect
	go build -o /dev/null ./_examples/input
	go build -o /dev/null ./_examples/date
	go build -o /dev/null ./_examples/spinner
	go build -o /dev/null ./_examples/table
	go build -o /dev/null ./_examples/callout
	go build -o /dev/null ./_examples/error
	go build -o /dev/null ./_examples/sections
	go build -o /dev/null ./_examples/keys
	go build -o /dev/null ./_examples/fields
	go build -o /dev/null ./_examples/list
	go build -o /dev/null ./_examples/steps
	go build -o /dev/null ./_examples/marks
	go build -o /dev/null ./_examples/status
	go build -o /dev/null ./_examples/prototype

# media runs every tape with vhs. Run it from the repo root.
media:
	mkdir -p docs/media
	$(foreach e,$(EXAMPLES),vhs _examples/$(e)/demo.tape &&) true
