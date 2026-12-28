import { useCallback, useEffect, useRef, useState } from "react";
import { fetchAPIKeyStatus, generateAPIKey, revokeAPIKey } from "../api";
import { useAsyncAction } from "../hooks/useAsyncAction";
import { getErrorMessage } from "../utils/getErrorMessage";
import Feedback from "./Feedback";

export default function APIKeySection() {
	const [hasKey, setHasKey] = useState(false);
	const [visibleKey, setVisibleKey] = useState("");
	const [loading, setLoading] = useState(true);
	const [loadError, setLoadError] = useState("");
	const requestRef = useRef<AbortController | null>(null);
	const { saving, feedback, setFeedback, run } = useAsyncAction();

	const load = useCallback(async () => {
		requestRef.current?.abort();
		const controller = new AbortController();
		requestRef.current = controller;
		setLoading(true);
		setLoadError("");
		try {
			const result = await fetchAPIKeyStatus(controller.signal);
			if (!controller.signal.aborted) setHasKey(result.has_api_key);
		} catch (err) {
			if (!controller.signal.aborted)
				setLoadError(getErrorMessage(err, "Failed to load API key status"));
		} finally {
			if (!controller.signal.aborted) setLoading(false);
		}
	}, []);

	useEffect(() => {
		load();
		return () => requestRef.current?.abort();
	}, [load]);

	const handleGenerate = () =>
		run(async () => {
			const res = await generateAPIKey();
			setVisibleKey(res.api_key);
			setHasKey(true);
			return "Copy this key now - it won't be shown again.";
		});

	const handleRevoke = () =>
		run(async () => {
			await revokeAPIKey();
			setHasKey(false);
			setVisibleKey("");
			return "API key revoked";
		});

	const handleCopy = async () => {
		try {
			await navigator.clipboard.writeText(visibleKey);
			setFeedback({ msg: "Copied to clipboard", type: "success" });
		} catch {
			setFeedback({ msg: "Failed to copy - clipboard access denied", type: "error" });
		}
	};

	if (loading || loadError) {
		return (
			<section className="settings-section">
				<h3>API Key</h3>
				{loading ? (
					<p role="status">Loading API key status...</p>
				) : (
					<>
						<p role="alert">{loadError}</p>
						<button type="button" className="btn btn-ghost settings-save-btn" onClick={load}>
							Retry
						</button>
					</>
				)}
			</section>
		);
	}

	return (
		<section className="settings-section">
			<h3>API Key</h3>
			<p className="settings-description">
				Use a Bearer token to authenticate API requests from scripts and automation.
			</p>
			{visibleKey && (
				<div className="api-key-display">
					<input type="text" readOnly value={visibleKey} aria-label="Generated API key" />
					<button type="button" className="btn btn-primary settings-save-btn" onClick={handleCopy}>
						Copy
					</button>
				</div>
			)}
			<div className="api-key-actions">
				<button
					type="button"
					className="btn btn-primary settings-save-btn"
					disabled={saving}
					onClick={handleGenerate}
				>
					{saving ? "Generating..." : hasKey ? "Regenerate" : "Generate"}
				</button>
				{hasKey && (
					<button
						type="button"
						className="btn btn-danger settings-danger-btn"
						disabled={saving}
						onClick={handleRevoke}
					>
						Revoke
					</button>
				)}
			</div>
			<Feedback msg={feedback.msg} type={feedback.type} className="settings-feedback" />
		</section>
	);
}
