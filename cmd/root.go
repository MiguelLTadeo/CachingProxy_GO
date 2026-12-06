/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/MiguelLTadeo/CachingProxy_GO/cmd/internal"
	"github.com/spf13/cobra"
)

var (
	port       int
	origin     string
	clearCache bool
)

// rootCmd é o comando principal: inicia o proxy ou limpa o cache de um proxy em execução
var rootCmd = &cobra.Command{
	Use:   "CachingProxy_GO",
	Short: "Servidor proxy com cache para requisições HTTP",
	Long: `CachingProxy_GO inicia um servidor proxy que encaminha as requisições
para um servidor de origem e guarda as respostas em memória.

Requisições repetidas para a mesma URL são respondidas direto do cache,
com o cabeçalho "X-Cache: HIT". Quando a resposta vem da origem, o
cabeçalho é "X-Cache: MISS". O cache guarda até 100 respostas e descarta
a menos usada recentemente (LRU) quando enche.

Exemplos:
  CachingProxy_GO --port 3000 --origin http://dummyjson.com
  CachingProxy_GO --clear-cache --port 3000`,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {

		if clearCache {
			if err := internal.StopServer(port); err != nil {
				return fmt.Errorf("não foi possível limpar o cache na porta %d: %w", port, err)
			}
			fmt.Println("cache limpo")
			return nil
		} else {
			if origin == "" {
				return fmt.Errorf("--origin é obrigatório")
			}
			if port < 1 || port > 65535 {
				return fmt.Errorf("--port inválida: %d", port)
			}

			c := internal.NewCache(100)

			return internal.InitServer(port, origin, c)
		}
	},
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.CachingProxy_GO.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().IntVarP(&port, "port", "p", 3000, "porta em que o proxy escuta")
	rootCmd.Flags().StringVarP(&origin, "origin", "o", "", "URL do servidor de origem")
	rootCmd.Flags().BoolVar(&clearCache, "clear-cache", false, "limpa o cache e sai")
}
