.PHONY: run tidy seed test

run:
	go run ./main.go

tidy:
	go mod tidy

# ローカルレコードを手動で追加するツール (動作確認用)
seed:
	go run ./cmd/seed/main.go

test:
	go test ./...

# 動作確認: dig で叩く
dig-local:
	dig @127.0.0.1 -p 5353 example.local A

dig-forward:
	dig @127.0.0.1 -p 5353 google.com A
