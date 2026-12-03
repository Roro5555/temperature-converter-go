# Temperature Converter

A small command-line tool written in Go that converts temperatures between Celsius and Fahrenheit. No dependencies, just Go 1.21 or newer.

## Usage

```bash
go run . 100          # 100.0 C = 212.0 F
go run . -f 98.6      # 98.6 F = 37.0 C
```

Build a binary:

```bash
go build -o temperature-converter-go
./temperature-converter-go 37
```

## Run the tests

```bash
go test ./...
```

## Files

- `main.go` - the converter
- `main_test.go` - unit tests
- `go.mod` - module definition

## License

MIT, see [LICENSE](LICENSE).
