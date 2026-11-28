package healthcheck

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"
)

// NewCommand 容器健康检查命令：请求本机 /healthz。
var NewCommand = &cobra.Command{
	Use:          "healthcheck",
	Short:        "Check local HTTP health endpoint",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		port := os.Getenv("HTTP_PORT")
		if port == "" {
			port = "8080"
		}
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%s/healthz", port))
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("health endpoint returned %d", resp.StatusCode)
		}
		return nil
	},
}
