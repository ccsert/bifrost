import { cn } from "@/lib/utils";
import { useTranslation } from "react-i18next";

type ModuleTitle = "home" | "rolesPermissions" | "auditLogs" | "approvals" | "projects" | "accessProfiles";

export function ModuleStatusView({ module, className }: { module?: ModuleTitle; className?: string }) {
	const { t } = useTranslation("shell");

	return (
		<section className={cn("mx-auto w-full max-w-3xl rounded-lg border bg-card px-6 py-8 sm:px-8", className)}>
			<h1 className="text-xl font-semibold tracking-tight">{module ? t(`nav.${module}`) : t("moduleStatus.unavailableTitle")}</h1>
			<p className="text-muted-foreground mt-2 text-sm">{module ? t("moduleStatus.planned") : t("moduleStatus.unavailable")}</p>
		</section>
	);
}