package main

import (
	"fmt"
	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use: "base",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("main")
		},
	}

	rootCmd.AddCommand(&cobra.Command{
		Use: "encode",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("encode")
		},
	})
	rootCmd.AddCommand(&cobra.Command{
		Use: "decode",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("decode")
		},
	})
	rootCmd.Execute()
}
