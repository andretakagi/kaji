import { useCallback, useEffect, useRef, useState } from "react";
import {
	downloadLocalRootCertificate,
	fetchACMEEmail,
	fetchDNSProvider,
	fetchGlobalToggles,
	updateACMEEmail,
	updateDNSProvider,
	updateGlobalToggles,
} from "../api";
import { useSettingsSection } from "../hooks/useSettingsSection";
import type { GlobalToggles } from "../types/api";
import { getErrorMessage } from "../utils/getErrorMessage";
import Feedback from "./Feedback";
import { Toggle } from "./Toggle";

type ChallengeType = "http-01" | "cloudflare";

const challengeOptions = [
	{ value: "http-01", label: "HTTP-01" },
	{ value: "cloudflare", label: "Cloudflare DNS" },
] as const;

export default function HttpsSettingsSection() {
	const [globalToggles, setGlobalToggles] = useState<GlobalToggles | null>(null);
	const [dnsTokenTouched, setDnsTokenTouched] = useState(false);
	const [saveWarning, setSaveWarning] = useState("");
	const [downloading, setDownloading] = useState(false);
	const [downloadError, setDownloadError] = useState("");
	const [loadError, setLoadError] = useState("");
	const loadRequest = useRef(0);
	const {
		values,
		setValues,
		saved,
		dirty: fieldsDirty,
		loaded,
		load,
		save,
		saving,
		feedback,
	} = useSettingsSection({
		httpsValue: "on" as GlobalToggles["auto_https"],
		acmeEmail: "",
		challengeType: "http-01" as ChallengeType,
		dnsToken: "",
	});

	const loadHttps = useCallback(() => {
		const request = ++loadRequest.current;
		setLoadError("");
		Promise.all([fetchGlobalToggles(), fetchACMEEmail(), fetchDNSProvider()])
			.then(([toggles, acmeResult, dnsResult]) => {
				if (request !== loadRequest.current) return;
				setGlobalToggles(toggles);
				load({
					httpsValue: toggles.auto_https,
					acmeEmail: acmeResult.email,
					challengeType: dnsResult.enabled ? "cloudflare" : "http-01",
					dnsToken: dnsResult.api_token ?? "",
				});
			})
			.catch((err) => {
				if (request === loadRequest.current)
					setLoadError(getErrorMessage(err, "Failed to load HTTPS settings"));
			});
	}, [load]);

	useEffect(() => {
		loadHttps();
		return () => {
			loadRequest.current++;
		};
	}, [loadHttps]);

	const httpsDirty = values.httpsValue !== saved.httpsValue;
	const acmeDirty = values.acmeEmail !== saved.acmeEmail;
	const challengeDirty = values.challengeType !== saved.challengeType;
	const dnsDirty = challengeDirty || (dnsTokenTouched && values.dnsToken !== "");
	const dirty = fieldsDirty || dnsDirty;

	const handleSave = () => {
		if (!globalToggles) return;
		setSaveWarning("");

		if (values.challengeType === "cloudflare" && !dnsTokenTouched && !saved.dnsToken) {
			setSaveWarning("Cloudflare API token is required for DNS challenges");
			return;
		}

		save(async (v) => {
			if (httpsDirty) {
				const updated = { ...globalToggles, auto_https: v.httpsValue };
				await updateGlobalToggles(updated);
				setGlobalToggles(updated);
			}
			if (acmeDirty) {
				await updateACMEEmail(v.acmeEmail);
			}
			if (dnsDirty) {
				await updateDNSProvider({
					enabled: v.challengeType === "cloudflare",
					api_token: dnsTokenTouched ? v.dnsToken : undefined,
				});
				setDnsTokenTouched(false);
			}
			return "Saved";
		});
	};

	return (
		<section className="settings-section">
			<h3>HTTPS</h3>
			{loaded && globalToggles ? (
				<>
					<div className="settings-field">
						<label htmlFor="global-https">Auto HTTPS</label>
						<select
							id="global-https"
							value={values.httpsValue}
							onChange={(e) => {
								setValues((prev) => ({
									...prev,
									httpsValue: e.target.value as GlobalToggles["auto_https"],
								}));
								setSaveWarning("");
							}}
							disabled={saving}
						>
							<option value="on">On</option>
							<option value="off">Off</option>
							<option value="disable_redirects">On without redirects</option>
						</select>
					</div>

					<div className="settings-field settings-field-spaced">
						<label htmlFor="acme-email">ACME email</label>
						<input
							id="acme-email"
							type="email"
							value={values.acmeEmail}
							onChange={(e) => {
								setValues((v) => ({ ...v, acmeEmail: e.target.value }));
								setSaveWarning("");
							}}
							placeholder="you@example.com"
							maxLength={254}
							disabled={saving}
						/>
						<span className="field-hint">
							Optional contact email for ACME. Internal CA does not use ACME email or DNS
							challenges.
						</span>
					</div>

					<div className="settings-field settings-field-spaced">
						<span className="settings-label" id="challenge-type-label">
							Challenge type
						</span>
						<Toggle
							options={challengeOptions}
							value={values.challengeType}
							onChange={(v: ChallengeType) => {
								setValues((prev) => ({ ...prev, challengeType: v }));
								setSaveWarning("");
							}}
							disabled={saving}
							aria-label="Challenge type"
						/>
						{values.challengeType === "cloudflare" && (
							<input
								type="password"
								value={dnsTokenTouched ? values.dnsToken : saved.dnsToken}
								onChange={(e) => {
									setValues((v) => ({ ...v, dnsToken: e.target.value }));
									setDnsTokenTouched(true);
									setSaveWarning("");
								}}
								onFocus={() => {
									if (!dnsTokenTouched) {
										setValues((v) => ({ ...v, dnsToken: "" }));
										setDnsTokenTouched(true);
									}
								}}
								onBlur={() => {
									if (dnsTokenTouched && values.dnsToken === "") {
										setDnsTokenTouched(false);
									}
								}}
								placeholder="Cloudflare API token"
								disabled={saving}
								autoComplete="off"
								className="settings-field-nested"
							/>
						)}
					</div>

					{saveWarning && <span className="settings-toggle-desc warning">{saveWarning}</span>}

					{dirty && (
						<button
							type="button"
							className="btn btn-primary settings-save-btn"
							disabled={saving}
							onClick={handleSave}
						>
							{saving ? "Saving..." : "Save"}
						</button>
					)}
					<Feedback msg={feedback.msg} type={feedback.type} />
				</>
			) : loadError ? (
				<>
					<Feedback msg={loadError} type="error" />
					<button type="button" className="btn btn-ghost settings-save-btn" onClick={loadHttps}>
						Retry HTTPS settings
					</button>
				</>
			) : (
				<p role="status">Loading HTTPS settings...</p>
			)}
			<div className="settings-field settings-field-spaced">
				<h4>Internal CA</h4>
				<p className="field-hint">
					Choose Internal CA on a domain or subdomain. Devices and browsers must trust this
					server&apos;s root certificate to avoid certificate warnings.
				</p>
				{globalToggles?.auto_https === "off" && (
					<p className="field-warning">
						Auto HTTPS is off. Selecting Internal CA does not enable HTTPS.
					</p>
				)}
				<button
					type="button"
					className="btn btn-secondary"
					disabled={downloading || saving}
					onClick={async () => {
						setDownloading(true);
						setDownloadError("");
						try {
							await downloadLocalRootCertificate();
						} catch (err) {
							setDownloadError(getErrorMessage(err, "Could not download root certificate"));
						} finally {
							setDownloading(false);
						}
					}}
				>
					{downloading ? "Downloading..." : "Download root certificate"}
				</button>
				{downloadError && (
					<p className="inline-error" role="alert">
						{downloadError}
					</p>
				)}
			</div>
		</section>
	);
}
