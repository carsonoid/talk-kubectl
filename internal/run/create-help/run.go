package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/create-help/`
const script = `
# START RUN OMIT
kubectl create --help
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
