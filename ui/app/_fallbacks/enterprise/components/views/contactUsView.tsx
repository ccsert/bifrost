import { ModuleStatusView } from "@/components/moduleStatusView";

interface Props {
	className?: string;
	icon: React.ReactNode;
	title: string;
	description?: string;
	readmeLink: string;
	align?: "middle" | "top";
	testIdPrefix?: string;
}

// Retain the fallback call signature for upstream pages that still provide sales copy.
export default function ContactUsView({ className }: Props) {
	return <ModuleStatusView className={className} />;
}