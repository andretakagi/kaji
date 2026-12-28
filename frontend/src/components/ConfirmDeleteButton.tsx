import { type ConfirmAction, useConfirmation } from "../hooks/useConfirmation";
import { DeleteIcon } from "./DeleteIcon";

interface ConfirmDeleteButtonProps {
	onConfirm: ConfirmAction;
	label: string;
	disabled?: boolean;
	deleting?: boolean;
	deletingLabel?: string;
}

export function ConfirmDeleteButton({
	onConfirm,
	label,
	disabled,
	deleting,
	deletingLabel,
}: ConfirmDeleteButtonProps) {
	const { confirming, busy, error, confirm, cancel, open } = useConfirmation(
		onConfirm,
		disabled,
		deleting,
	);

	if (confirming) {
		return (
			<span className="delete-confirm">
				<button type="button" className="confirm-yes" onClick={confirm} disabled={disabled || busy}>
					{busy ? (deletingLabel ?? "Deleting...") : "Delete"}
				</button>
				<button type="button" className="confirm-no" onClick={cancel} disabled={busy}>
					No
				</button>
				{error && <span role="alert">{error}</span>}
			</span>
		);
	}

	return (
		<button
			type="button"
			className="delete-btn"
			onClick={open}
			disabled={disabled || busy}
			title={label}
			aria-label={label}
		>
			<DeleteIcon />
		</button>
	);
}
