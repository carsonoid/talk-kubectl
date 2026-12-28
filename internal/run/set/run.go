package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/set/`
const script = `
# START RUN OMIT
kubectl set image deployment/web nginx=nginx:1.27
kubectl annotate deployment/web kubernetes.io/change-cause="update nginx to 1.27"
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
