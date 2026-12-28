import { type ReactNode, useEffect, useId, useRef } from "react";

interface Props {
	title: string;
	children: ReactNode;
	confirmLabel: string;
	onConfirm: () => void;
	onCancel: () => void;
}

export default function ConfirmDialog({
	title,
	children,
	confirmLabel,
	onConfirm,
	onCancel,
}: Props) {
	const dialogRef = useRef<HTMLDialogElement>(null);
	const cancelRef = useRef<HTMLButtonElement>(null);
	const titleId = useId();
	const descriptionId = useId();

	useEffect(() => {
		const dialog = dialogRef.current;
		if (!dialog) return;
		const opener = document.activeElement;
		dialog.showModal();
		cancelRef.current?.focus();
		return () => {
			dialog.close();
			if (opener instanceof HTMLElement && opener.isConnected) opener.focus();
		};
	}, []);

	return (
		<dialog
			ref={dialogRef}
			className="confirm-dialog"
			aria-labelledby={titleId}
			aria-describedby={descriptionId}
			onCancel={(event) => {
				event.preventDefault();
				onCancel();
			}}
		>
			<h4 id={titleId}>{title}</h4>
			<p id={descriptionId}>{children}</p>
			<div className="confirm-dialog-actions">
				<button ref={cancelRef} type="button" className="btn btn-ghost" onClick={onCancel}>
					Cancel
				</button>
				<button type="button" className="btn btn-danger" onClick={onConfirm}>
					{confirmLabel}
				</button>
			</div>
		</dialog>
	);
}
