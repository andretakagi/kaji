import { useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { ConfirmActionButton } from "../src/components/ConfirmActionButton";
import { ConfirmDeleteButton } from "../src/components/ConfirmDeleteButton";
import { usePolledData } from "../src/hooks/usePolledData";

interface Read {
	id: number;
	resolve: (value: number) => void;
	reject: (error: Error) => void;
}

function Controls() {
	const [reads, setReads] = useState<Read[]>([]);
	const sequence = useRef(0);
	const [enabled, setEnabled] = useState(true);
	const [resource, setResource] = useState("first");
	const polled = usePolledData({
		fetcher: () =>
			new Promise<number>((resolve, reject) => {
				const id = ++sequence.current;
				// Intentionally ignore abort to exercise the stale-result guard too.
				setReads((prev) => [...prev, { id, resolve, reject }]);
			}),
		initialData: 0,
		errorPrefix: "Read failed",
		enabled,
		resourceKey: resource,
	});
	const [disabled, setDisabled] = useState(false);
	const [confirmations, setConfirmations] = useState(0);
	const confirmRef = useRef<((ok: boolean) => void) | null>(null);
	const rejectConfirmRef = useRef<((error: Error) => void) | null>(null);
	const confirm = () => {
		setConfirmations((n) => n + 1);
		return new Promise<boolean>((resolve, reject) => {
			confirmRef.current = resolve;
			rejectConfirmRef.current = reject;
		});
	};
	return (
		<>
			<output aria-label="Value">{polled.data}</output>
			<output aria-label="Error">{polled.error}</output>
			<output aria-label="Read count">{reads.length}</output>
			<button type="button" onClick={polled.reload}>
				Reload
			</button>
			<button type="button" onClick={() => polled.setData(99)}>
				Local update
			</button>
			<button type="button" onClick={() => setEnabled(false)}>
				Disable polling
			</button>
			<button type="button" onClick={() => setResource("second")}>
				Change resource
			</button>
			{reads.map((read) => (
				<div key={read.id}>
					<button type="button" onClick={() => read.resolve(read.id)}>
						Resolve {read.id}
					</button>
					<button type="button" onClick={() => read.reject(new Error("Old failure"))}>
						Reject {read.id}
					</button>
				</div>
			))}
			<button type="button" onClick={() => setDisabled((value) => !value)}>
				Toggle disabled
			</button>
			<ConfirmDeleteButton label="Delete item" onConfirm={confirm} disabled={disabled} />
			<ConfirmActionButton
				trigger="Restore item"
				confirmLabel="Restore"
				onConfirm={confirm}
				disabled={disabled}
			/>
			<output aria-label="Confirm count">{confirmations}</output>
			<button type="button" onClick={() => confirmRef.current?.(false)}>
				Fail action
			</button>
			<button type="button" onClick={() => confirmRef.current?.(true)}>
				Finish action
			</button>
			<button
				type="button"
				onClick={() => rejectConfirmRef.current?.(new Error("Action rejected"))}
			>
				Reject action
			</button>
		</>
	);
}

const root = document.getElementById("root");
if (root) createRoot(root).render(<Controls />);
