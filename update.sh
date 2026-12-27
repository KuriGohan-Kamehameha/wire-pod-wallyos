#!/bin/bash

if [[ $EUID -ne 0 && $(uname -s) != "Darwin" ]]; then
    echo "This script must be run as root: sudo ./update.sh"
    exit 1
fi

# ensure all required packages are installed
if [[ $(uname -a) == *"Darwin"* ]]; then
    TARGET="darwin"
    echo "macOS detected."
elif [[ -f /usr/bin/apt ]]; then
    TARGET="debian"
    echo "Debian-based Linux detected."
elif [[ -f /usr/bin/pacman ]]; then
    TARGET="arch"
    echo "Arch Linux detected."
elif [[ -f /usr/bin/dnf ]]; then
    TARGET="fedora"
    echo "Fedora/openSUSE detected."
fi

if [[ ${TARGET} == "debian" ]]; then
    sudo apt update -y
    sudo apt install -y wget openssl net-tools libsox-dev libopus-dev make iproute2 xz-utils libopusfile-dev pkg-config gcc curl g++ unzip avahi-daemon git libasound2-dev libsodium-dev
elif [[ ${TARGET} == "arch" ]]; then
    sudo pacman -Sy --noconfirm
    sudo pacman -S --needed --noconfirm wget openssl net-tools sox opus make iproute2 opusfile curl unzip avahi git libsodium
elif [[ ${TARGET} == "fedora" ]]; then
    sudo dnf update
    sudo dnf install -y wget openssl net-tools sox opus make opusfile curl unzip avahi git libsodium-devel
elif [[ ${TARGET} == "darwin" ]]; then
    sudo -u $SUDO_USER brew update
    sudo -u $SUDO_USER brew install wget pkg-config opus opusfile
fi

if [[ ! -d ./chipper ]]; then
  echo "This must be run in the wire-pod/ directory."
  exit 1
fi

git fetch --all
git reset --hard origin/main
source ./goenv.sh
# with your own Whisper server (or OpenAI's) wire-pod runs the ready-made build
if grep -q '^export STT_SERVICE=whisper$' ./chipper/source.sh 2>/dev/null; then
    exec ./update-release.sh --force
fi

if [[ -f ./chipper/chipper ]]; then
    getGo || exit 1
    cd chipper
    source source.sh
    BUILD=(build -tags "nolibopusfile" -ldflags="-X 'github.com/kercre123/wire-pod/chipper/pkg/vars.CommitSHA=$(git rev-parse --short HEAD)'" -o chipper.new)
    export CGO_ENABLED=1
    echo "Building wire-pod (${STT_SERVICE})..."
    # wire-pod keeps running until the new build is ready
    case "${STT_SERVICE}" in
        leopard)
            "${GO}" "${BUILD[@]}" cmd/leopard/main.go ;;
        vosk)
            LD_LIBRARY_PATH="${VOSK_DIR}:$LD_LIBRARY_PATH" CGO_LDFLAGS="-L ${VOSK_DIR} -lvosk -ldl -lpthread" CGO_CFLAGS="-I${VOSK_DIR}" "${GO}" "${BUILD[@]}" cmd/vosk/main.go ;;
        whisper.cpp)
            W="$(pwd)/../whisper.cpp"
            LIBRARY_PATH="$W" CGO_LDFLAGS="-L$W -L$W/build_go/src -L$W/build_go/ggml/src" CGO_CFLAGS="-I$W -I$W/include -I$W/ggml/include" "${GO}" "${BUILD[@]}" cmd/experimental/whisper.cpp/main.go ;;
        coqui)
            LD_LIBRARY_PATH="/root/.coqui/:$LD_LIBRARY_PATH" CGO_CXXFLAGS="-I/root/.coqui/" CGO_LDFLAGS="-L/root/.coqui/" "${GO}" "${BUILD[@]}" cmd/coqui/main.go ;;
        *)
            false ;;
    esac || {
        rm -f chipper.new
        echo "The new version couldn't be built for ${STT_SERVICE}. wire-pod keeps running the version it had."
        exit 1
    }
    systemctl stop wire-pod
    mv chipper.new chipper
    systemctl daemon-reload
    systemctl start wire-pod
    echo "wire-pod is now running with the updated code!"
fi
echo
echo "Updated successfully!"
echo
