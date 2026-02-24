# svg2png

`rsvg-convert`를 사용해 SVG를 PNG로 변환하는 로컬 CLI 도구입니다.

## 요구사항

- Go 1.22+
- `rsvg-convert` (librsvg)

macOS(Homebrew) 예시:

```bash
brew install librsvg
```

## 빌드

```bash
make build
```

산출물: `bin/svg2png`

## 사용법

단일 파일 변환:

```bash
./bin/svg2png -i ./assets/logo.svg -o ./out/logo.png
```

디렉토리 변환(기본: 비재귀):

```bash
./bin/svg2png -i ./assets/svg -o ./out/png
```

디렉토리 재귀 변환:

```bash
./bin/svg2png -i ./assets/svg -o ./out/png -r
```

워커 수 지정:

```bash
./bin/svg2png -i ./assets/svg -o ./out/png -r -w 8
```

위 경우 입력 상대경로를 유지하면서 `.svg`를 `.png`로 바꿔 생성합니다.

장문 옵션도 동일하게 사용할 수 있습니다:

```bash
./bin/svg2png --in ./assets/svg --out ./out/png --recursive --workers auto
```

## 종료코드

- `0`: 전체 성공
- `1`: 검증 실패 또는 일부/전체 변환 실패

## 품질 게이트

```bash
make ci
```

포함 항목:

- `fmt-check`
- `go vet`
- `go test -race`
- 커버리지 임계치 검사(기본 80%)
- 빌드 확인

검사 + 빌드 + 설치(절대경로 심링크):

```bash
make ci-install
```

위 타겟은 `bin/svg2png`를 빌드한 뒤 `/usr/local/bin/svg2png`에 절대경로 심링크를 생성합니다.
