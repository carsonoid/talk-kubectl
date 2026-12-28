package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/expose/`
const script = `
# START RUN OMIT
kubectl expose deployment web --port=80
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
