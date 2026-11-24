package autodeploy

import (
	"errors"
	"fmt"

	"github.com/databricks/cli/cmd/root"
	"github.com/databricks/cli/libs/agent"
	"github.com/databricks/cli/libs/cmdio"
	"github.com/databricks/cli/libs/gitwebhooks"
	"github.com/spf13/cobra"
)

func newDeleteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Stop auto-deploying this bundle target",
		Long: `Stop auto-deploying this bundle target.

Deletes the target's auto-deploy trigger and the job that runs its deploys.
The service keeps the trigger's past attempts, but the attempts command can no
longer show them.`,
		Args: root.NoArgs,
	}

	var autoApprove bool
	cmd.Flags().BoolVar(&autoApprove, "auto-approve", false, "Skip the confirmation prompt")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		// Checked before the bundle loads: without a terminal, nothing else decides the outcome.
		if !autoApprove && !cmdio.IsPromptSupported(cmd.Context()) {
			return errors.New("this deletes the auto-deploy trigger of the bundle target and the job that runs its deploys. To proceed, use --auto-approve." + agent.AgentNotice())
		}

		t, api, err := loadTrigger(cmd)
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		found, err := findTrigger(ctx, api, t)
		if errors.Is(err, errNoTrigger) {
			return fmt.Errorf("target %s has no auto-deploy trigger that you can view, so there is nothing to delete", t.target)
		}
		if err != nil {
			return err
		}

		if !autoApprove {
			ok, err := cmdio.AskYesOrNo(ctx, fmt.Sprintf("Delete the auto-deploy trigger of target %s?", t.target))
			if err != nil {
				return err
			}
			if !ok {
				cmdio.LogString(ctx, "Delete cancelled.")
				return nil
			}
		}

		err = api.DeleteWebhookTrigger(ctx, gitwebhooks.DeleteWebhookTrigger{
			RepoURL:     found.RepoURL,
			GitProvider: found.GitProvider,
			TriggerConfig: &gitwebhooks.DeploymentTriggerConfig{
				PushEvent: found.TriggerConfig.PushEvent,
				DabsDeploy: &gitwebhooks.DabsDeployTarget{
					BundleYmlRepoPath: t.bundlePath,
					DeploymentMode:    t.target,
				},
			},
		})
		if err != nil {
			return err
		}
		cmdio.LogString(ctx, fmt.Sprintf("Deleted the auto-deploy trigger of target %s.", t.target))
		return nil
	}

	return cmd
}
