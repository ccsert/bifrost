import { ModuleStatusView } from "@/components/moduleStatusView";
import { IS_FORK_UI } from "@/lib/constants/config";
import { createFileRoute, redirect } from "@tanstack/react-router";

function ApprovalsPage() {
	return (
		<div className="mx-auto w-full p-4">
			<ModuleStatusView module="approvals" />
		</div>
	);
}

export const Route = createFileRoute("/workspace/governance/approvals")({
	beforeLoad: () => {
		if (!IS_FORK_UI) throw redirect({ to: "/workspace/dashboard", replace: true });
	},
	component: ApprovalsPage,
});