package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/api-versions/`
const script = `
# START RUN OMIT
kubectl api-versions
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
