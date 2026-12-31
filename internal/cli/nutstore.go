package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/x/term"
	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/nutstore"
	"github.com/spf13/cobra"
)

var nutstoreCmd = &cobra.Command{Use: "nutstore", Short: "Upload files to a Nutstore folder", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() }}

var nutstoreLoginCmd = &cobra.Command{Use: "login [email]", Short: "Log in with a Nutstore WebDAV app password", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
	email := strings.TrimSpace(args[0])
	if email == "" {
		return errors.New("email is required")
	}
	if !term.IsTerminal(os.Stdin.Fd()) {
		return errors.New("login requires a terminal to read the app password securely")
	}
	fmt.Fprint(cmd.ErrOrStderr(), "Nutstore WebDAV app password: ")
	secret, err := term.ReadPassword(os.Stdin.Fd())
	fmt.Fprintln(cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	password := strings.TrimSpace(string(secret))
	if password == "" {
		return errors.New("app password is required")
	}
	c := nutstore.Client{Email: email, Password: password}
	if err := c.Verify(cmd.Context(), "/"); err != nil {
		return err
	}
	if err := config.SaveNutstore(config.NutstoreCredentials{Email: email, Password: password}); err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), "Logged in to Nutstore.")
	return nil
}}

var nutstoreLogoutCmd = &cobra.Command{Use: "logout", Short: "Remove the saved Nutstore login", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
	removed, err := config.RemoveNutstore()
	if err != nil {
		return err
	}
	if removed {
		fmt.Fprintln(cmd.OutOrStdout(), "Logged out of Nutstore.")
	} else {
		fmt.Fprintln(cmd.OutOrStdout(), "Not logged in to Nutstore.")
	}
	return nil
}}

var nutstoreUploadCmd = &cobra.Command{Use: "upload <file>", Short: "Upload a file to a specific Nutstore folder", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
	creds, err := config.LoadNutstore()
	if err != nil {
		return err
	}
	folder, err := cmd.Flags().GetString("folder")
	if err != nil {
		return err
	}
	if strings.TrimSpace(folder) == "" {
		return errors.New("specify an existing remote folder with --folder")
	}
	local, err := expandTilde(args[0])
	if err != nil {
		return err
	}
	c := nutstore.Client{Email: creds.Email, Password: creds.Password}
	if err := c.Upload(cmd.Context(), folder, local); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Uploaded %s to Nutstore folder %s.\n", args[0], folder)
	return nil
}}

func init() {
	nutstoreUploadCmd.Flags().String("folder", "", "Existing folder in Nutstore, such as /Books/EPUB")
	nutstoreCmd.AddCommand(nutstoreLoginCmd, nutstoreLogoutCmd, nutstoreUploadCmd)
	rootCmd.AddCommand(nutstoreCmd)
}
