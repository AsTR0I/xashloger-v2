#!/bin/bash

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
ROOT_DIR=$(cd "$SCRIPT_DIR/.." && pwd)
SRC_DIR="$ROOT_DIR/src"
PUBLIC_DIR="$ROOT_DIR/public"
BIN_DIR="$PUBLIC_DIR/bin"
BUILD_DIR="$PUBLIC_DIR/builds"
APP_NAME="mvnoProxy"
COMMIT=$(git rev-parse --short HEAD)
COMMIT_DATE=$(git log -1 --format=%cd --date=format:'%Y-%m-%d_%H:%M:%S')

VERSION="$(sh ./build_version.sh)"

ARCHITECTURES=("amd64" "386" "arm64")
PLATFORMS=("linux" "freebsd" "windows" "darwin")
EXCLUDE_FREEBSD_386=true

for PLATFORM in "${PLATFORMS[@]}"; do
    for ARCH in "${ARCHITECTURES[@]}"; do
        # Skipping FreeBSD 386
        if [[ "$PLATFORM" == "freebsd" && "$ARCH" == "386" && "$EXCLUDE_FREEBSD_386" == true ]]; then
            echo "⚠️ Skipping FreeBSD 386 compilation (not supported)"
            continue
        fi

        # Create directories if they don't exist
        BIN_PATH="${BIN_DIR}/${PLATFORM}/${ARCH}"
        BUILD_PATH="${BUILD_DIR}/${PLATFORM}/${ARCH}"
        mkdir -p "$BIN_PATH" "$BUILD_PATH"

        # Define binary name with .exe for Windows
        if [[ "$PLATFORM" == "windows" ]]; then
            BIN_NAME="${APP_NAME}.exe"
        else
            BIN_NAME="${APP_NAME}"
        fi
        
        OUTPUT_PATH="${BIN_PATH}/${BIN_NAME}"
        echo "🚀 Compiling for ${PLATFORM}/${ARCH}..."  
        (cd "$SRC_DIR" && GOOS=$PLATFORM GOARCH=$ARCH go build -o "$OUTPUT_PATH" -ldflags "-s -w -X github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/appinfo.Version=$VERSION -X github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/appinfo.Commit=$COMMIT -X github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/appinfo.CommitDate=$COMMIT_DATE" ./cmd/app)

        if [ $? -eq 0 ]; then
            echo "✅ Compilation finished: ${OUTPUT_PATH}"

            # Для Windows используем .zip, для остальных .tar.gz
            if [[ "$PLATFORM" == "windows" ]]; then
                BUILD_ARCHIVE="${BUILD_PATH}/${APP_NAME}.zip"
                
                # Check if the archive exists, and remove it if it does
                if [ -f "$BUILD_ARCHIVE" ]; then
                    echo "⚠️ Archive already exists. Removing the old one."
                    rm "$BUILD_ARCHIVE"
                fi

                echo "📦 Archiving to ${BUILD_ARCHIVE}..."
                # Create zip archive for Windows
                (cd "$BIN_PATH" && zip -r "$BUILD_ARCHIVE" "$BIN_NAME")
            else
                BUILD_ARCHIVE="${BUILD_PATH}/${APP_NAME}.tar.gz"

                # Check if the archive exists, and remove it if it does
                if [ -f "$BUILD_ARCHIVE" ]; then
                    echo "⚠️ Archive already exists. Removing the old one."
                    rm "$BUILD_ARCHIVE"
                fi

                echo "📦 Archiving to ${BUILD_ARCHIVE}..."
                # Create tar.gz archive for Unix-like systems
                tar -czf "$BUILD_ARCHIVE" -C "$BIN_PATH" "$BIN_NAME"
            fi
        else
            echo "❌ Compilation error for ${PLATFORM}/${ARCH}"
        fi
    done
done
