package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"

	"github.com/fatih/color"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

var (
	jsonKeyPattern = regexp.MustCompile(`^.*\.json$`)
	yamlKeyPattern = regexp.MustCompile(`^.*\.ya?ml$`)
)

func exitWithError(err any) {
	red := color.New(color.FgRed).PrintfFunc()
	red("Error: ")
	fmt.Printf("%v\n", err)
	os.Exit(1)
}

func must[T any](obj T, err error) T {
	if err != nil {
		exitWithError(err)
	}
	return obj
}

func printJson(d []byte) {
	v := map[string]any{}
	err := json.Unmarshal(d, &v)
	if err != nil {
		exitWithError(err)
	}
	p := must(json.MarshalIndent(v, "", "  "))
	fmt.Println(string(p))
}

func printYaml(d []byte) {
	// could make pretty with keys
	printRaw(d)
}

func printRaw(d []byte) {
	fmt.Println(string(d))
}

func main() {
	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		clientcmd.NewDefaultClientConfigLoadingRules(),
		&clientcmd.ConfigOverrides{},
	)
	config := must(kubeConfig.ClientConfig())
	clientset := must(kubernetes.NewForConfig(config))

	namespace := flag.String("n", "default", "k8s namespace")
	flag.Parse()

	args := flag.Args()
	if numArgs := len(args); numArgs == 0 {
		exitWithError("missing secret name")
	} else if numArgs > 1 {
		exitWithError(fmt.Errorf("unexpected command line arguments %d > 1", numArgs))
	}
	secretName := args[0]

	client := clientset.CoreV1().Secrets(*namespace)
	secret := must(client.Get(context.Background(), secretName, metav1.GetOptions{}))
	keys := slices.Sorted(maps.Keys(secret.Data))

	if len(keys) == 0 {
		fmt.Println("no data")
	}

	for _, key := range keys {
		fmt.Printf("------------- %s -------------\n", key)
		data := secret.Data[key]
		if jsonKeyPattern.MatchString(key) {
			printJson(data)
		} else if yamlKeyPattern.MatchString(key) {
			printYaml(data)
		} else {
			printRaw(data)
		}
	}
}
