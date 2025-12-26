package main

import (
	"context"
	"flag"
	"fmt"
	"strconv"
	"sync"

	"github.com/moby/moby/client"
)

func contcreate(apiClient *client.Client, name string, wg *sync.WaitGroup) {
	defer wg.Done()
	result, err := apiClient.ContainerCreate(context.Background(), client.ContainerCreateOptions{Name: name, Image: "hello-world"})
	if err != nil {
		panic(err)
	}
	fmt.Println("created:", result.ID[:12])

}

func create(apiClient *client.Client, no int, wg *sync.WaitGroup) {
	wg.Add(no)
	for i := 0; i < no; i++ {

		namer := "no" + strconv.Itoa(i)
		go contcreate(apiClient, namer, wg)

	}
	wg.Wait()

}
func main() {
	var wg sync.WaitGroup
	ps := flag.Bool("ps", false, "show all containers ")
	del := flag.Bool("del", false, "delete all ")
	cre := flag.Int("create", 0, "create fake containers and stop them ")
	flag.Parse()
	apiClient, err := client.New(client.FromEnv)
	if err != nil {
		panic(err)
	}
	if *cre != 0 {

		create(apiClient, *cre, &wg)

	}
	if *ps {
		containers, err := apiClient.ContainerList(context.Background(), client.ContainerListOptions{All: true})
		if err != nil {
			panic(err)
		}

		for _, ctr := range containers.Items {
			fmt.Printf("%s\n %s\n (status: %s)\n", ctr.ID[:10], ctr.Image, ctr.Status)
		}
	}

	if *del {
		var contid []string
		containers, err := apiClient.ContainerList(context.Background(), client.ContainerListOptions{All: true})
		if err != nil {
			panic(err)
		}
		for _, ctr := range containers.Items {
			contid = append(contid, ctr.ID)
		}
		wg.Add(len(contid))
		for _, id := range contid {
			go func(containerID string) {
				defer wg.Done()
				result, err := apiClient.ContainerRemove(context.Background(), containerID, client.ContainerRemoveOptions{Force: true})
				if err != nil {
					panic(err)
				}
				fmt.Printf("removed %s %s\n", containerID, result)
			}(id)

		}
		wg.Wait()
	}

	fmt.Println("competed the main thread ")

}
