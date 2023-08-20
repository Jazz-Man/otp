package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xlzd/gotp"
)

var Secret string

// getCmd represents the get command
var getCmd = &cobra.Command{
	Use:   "get-otp",
	Short: "Golang OTP(One-Time Password)",
	Long:  `GOTP is a Golang package for generating and verifying one-time passwords. It can be used to implement two-factor (2FA) or multi-factor (MFA) authentication methods in anywhere that requires users to log in.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Current OTP is:", gotp.NewDefaultTOTP(Secret).Now())
	},
}

func init() {
	getCmd.Flags().StringVarP(&Secret, "secret", "s", "", "OTP Secret (required)")
	getCmd.MarkFlagRequired("secret")

	rootCmd.AddCommand(getCmd)
}
