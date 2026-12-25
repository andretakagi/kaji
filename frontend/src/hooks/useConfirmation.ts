import { useRef, useState } from "react";
import { getErrorMessage } from "../utils/getErrorMessage";

export type ConfirmAction = () => boolean | void | Promise<boolean> | Promise<void>;

export function useConfirmation(onConfirm: ConfirmAction, disabled = false, acting = false) {
	const [confirming, setConfirming] = useState(false);
	const [pending, setPending] = useState(false);
	const [error, setError] = useState("");
	const pendingRef = useRef(false);
	const busy = pending || acting;

	const confirm = async () => {
		if (disabled || acting || pendingRef.current) return;
		pendingRef.current = true;
		setPending(true);
		setError("");
		try {
			if ((await onConfirm()) !== false) setConfirming(false);
		} catch (err) {
			setError(getErrorMessage(err, "Action failed. Try again."));
		} finally {
			pendingRef.current = false;
			setPending(false);
		}
	};

	return {
		confirming,
		busy,
		error,
		confirm,
		open: () => {
			if (!disabled && !busy) {
				setError("");
				setConfirming(true);
			}
		},
		cancel: () => {
			if (!busy) {
				setConfirming(false);
				setError("");
			}
		},
	};
}
