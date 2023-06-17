package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xlzd/gotp"
)

var Secret string

// getCmd represents the get command
var getCmd = &cobra.Command{
	Use:   "get",
	Short: "A brief description of your command",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Current OTP is:", gotp.NewDefaultTOTP(Secret).Now())
	},
}

func init() {
	getCmd.Flags().StringVarP(&Secret, "secret", "s", "", "OTP Secret (required)")
	getCmd.MarkFlagRequired("secret")

	rootCmd.AddCommand(getCmd)
}
