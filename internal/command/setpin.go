package command

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/theepan/chorely/internal/api"
	"github.com/theepan/chorely/internal/config"
	"github.com/theepan/chorely/internal/store"
	"github.com/theepan/chorely/internal/store/db"
)

var setpinPIN string

var setpinCmd = &cobra.Command{
	Use:   "setpin",
	Short: "Set a parent PIN",
	RunE: func(cmd *cobra.Command, args []string) error {
		pin, err := resolvePIN(setpinPIN)
		if err != nil {
			return err
		}

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("load config: %w", err)
		}
		if cfg.DatabaseURL == "" {
			return errors.New("DATABASE_URL is required to set the PIN")
		}

		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}

		st, err := store.New(ctx, cfg.DatabaseURL, cfg.DBSchema)
		if err != nil {
			return fmt.Errorf("open store: %w", err)
		}
		defer st.Close()

		hash, err := api.HashPIN(pin)
		if err != nil {
			return fmt.Errorf("hash PIN: %w", err)
		}

		if err := st.Queries().SetConfig(ctx, db.SetConfigParams{
			Key:   "pin_hash",
			Value: hash,
		}); err != nil {
			return fmt.Errorf("store PIN: %w", err)
		}

		fmt.Fprintln(cmd.OutOrStdout(), "Parent PIN set.")
		return nil
	},
}

func init() {
	setpinCmd.Flags().StringVar(&setpinPIN, "pin", "", "Parent PIN (falls back to CHORELY_PIN env, then a prompt)")
}

// resolvePIN determines the PIN from the --pin flag, the CHORELY_PIN environment
// variable, or an interactive stdin prompt, in that order. The PIN must be
// non-empty.
func resolvePIN(flag string) (string, error) {
	pin := strings.TrimSpace(flag)
	if pin == "" {
		pin = strings.TrimSpace(os.Getenv("CHORELY_PIN"))
	}
	if pin == "" {
		fmt.Print("Enter parent PIN: ")
		reader := bufio.NewReader(os.Stdin)
		line, err := reader.ReadString('\n')
		if err != nil && line == "" {
			return "", fmt.Errorf("read PIN: %w", err)
		}
		pin = strings.TrimSpace(line)
	}
	if pin == "" {
		return "", errors.New("PIN must not be empty")
	}
	return pin, nil
}
