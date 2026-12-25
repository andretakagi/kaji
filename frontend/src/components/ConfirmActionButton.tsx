import type { ReactNode } from "react";
import { cn } from "../cn";
import { type ConfirmAction, useConfirmation } from "../hooks/useConfirmation";

interface ConfirmActionButtonProps {
	onConfirm: ConfirmAction;
	trigger: ReactNode;
	confirmLabel?: string;
	confirmingLabel?: string;
	cancelLabel?: string;
	variant?: "danger" | "primary" | "ghost";
	disabled?: boolean;
	acting?: boolean;
	className?: string;
}

export function ConfirmActionButton({
	onConfirm,
	trigger,
	confirmLabel = "Yes",
	confirmingLabel,
	cancelLabel = "Cancel",
	variant = "danger",
	disabled,
	acting,
	className,
}: ConfirmActionButtonProps) {
	const { confirming, busy, error, confirm, cancel, open } = useConfirmation(
		onConfirm,
		disabled,
		acting,
	);

	if (confirming) {
		return (
			<span className={cn("confirm-inline", className)}>
				<button
					type="button"
					className={`btn btn-${variant} btn-sm`}
					onClick={confirm}
					disabled={disabled || busy}
				>
					{busy && confirmingLabel ? confirmingLabel : confirmLabel}
				</button>
				<button type="button" className="btn btn-ghost btn-sm" onClick={cancel} disabled={busy}>
					{cancelLabel}
				</button>
				{error && <span role="alert">{error}</span>}
			</span>
		);
	}

	return (
		<button
			type="button"
			className={cn("btn", `btn-${variant}`, "btn-sm", className)}
			onClick={open}
			disabled={disabled || busy}
		>
			{trigger}
		</button>
	);
}
