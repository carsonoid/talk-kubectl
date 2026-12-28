package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/rollout/`
const script = `
# START RUN OMIT
kubectl rollout history deployment/web

# roll back to the previous revision
kubectl rollout undo deployment/web
kubectl rollout status deployment/web

kubectl rollout history deployment/web
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
