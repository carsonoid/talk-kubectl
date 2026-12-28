package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/k3d-install/`
const script = `
# START RUN OMIT
curl -s https://raw.githubusercontent.com/k3d-io/k3d/main/install.sh | USE_SUDO=false K3D_INSTALL_DIR=/tmp bash
/tmp/k3d version
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
