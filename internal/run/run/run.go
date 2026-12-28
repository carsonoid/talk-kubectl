package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/run/`
const script = `
# START RUN OMIT
kubectl run test --image=nginx
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
