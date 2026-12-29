import { useId, useState } from "react";
import { cn } from "../cn";
import type {
	CertificateSource,
	DomainToggles,
	ErrorConfig,
	FileServerConfig,
	HttpMethod,
	PathMatch,
	RedirectConfig,
	ReverseProxyConfig,
	Rule,
	StaticResponseConfig,
	UpdateRuleRequest,
} from "../types/domain";
import {
	defaultDomainToggles,
	defaultErrorConfig,
	defaultFileServerConfig,
	defaultRedirectConfig,
	defaultReverseProxyConfig,
	defaultStaticResponseConfig,
	handlerLabels,
	httpMethodOptions,
	normalizeRewrite,
	pathMatchLabels,
	pathMatchOptions,
	rewriteForHandler,
} from "../types/domain";
import { getErrorMessage } from "../utils/getErrorMessage";
import { moveStripPrefix, pathPrefix } from "../utils/pathPrefix";
import { pathMatchWarning, validateRule } from "../utils/validate";
import CertificateSourceField from "./CertificateSourceField";
import CollapsibleCard from "./CollapsibleCard";
import { ConfirmDeleteButton } from "./ConfirmDeleteButton";
import { DomainToggleGrid } from "./DomainToggleGrid";
import { RuleDetails } from "./RuleDetails";
import RuleEditor from "./RuleEditor";
import { Toggle } from "./Toggle";

export function normalizeToggles(t: DomainToggles | null | undefined): DomainToggles {
	const base = defaultDomainToggles;
	if (!t) return base;
	return {
		force_https: t.force_https ?? base.force_https,
		compression: t.compression ?? base.compression,
		access_log: t.access_log ?? base.access_log,
		auth: {
			mode: t.auth?.mode ?? base.auth.mode,
			basic_auth: { ...base.auth.basic_auth, ...(t.auth?.basic_auth ?? {}) },
		},
		ip_filtering: { ...base.ip_filtering, ...(t.ip_filtering ?? {}) },
		error_pages: t.error_pages ?? base.error_pages,
		request_body_max_size: t.request_body_max_size ?? base.request_body_max_size,
		headers: {
			request: { ...base.headers.request, ...(t.headers?.request ?? {}) },
			response: { ...base.headers.response, ...(t.headers?.response ?? {}) },
		},
	};
}

export function normalizeRule(rule: Rule): Rule {
	const r = { ...rule, rewrite: normalizeRewrite(rule.rewrite) };
	switch (r.handler_type) {
		case "reverse_proxy": {
			const c = (r.handler_config ?? {}) as Partial<ReverseProxyConfig>;
			const base = defaultReverseProxyConfig;
			return {
				...r,
				handler_config: {
					upstream: c.upstream ?? base.upstream,
					tls_skip_verify: c.tls_skip_verify ?? base.tls_skip_verify,
					websocket_passthrough: c.websocket_passthrough ?? base.websocket_passthrough,
					load_balancing: { ...base.load_balancing, ...(c.load_balancing ?? {}) },
					header_up: { ...base.header_up, ...(c.header_up ?? {}) },
					header_down: { ...base.header_down, ...(c.header_down ?? {}) },
					health_checks: {
						...base.health_checks,
						...(c.health_checks ?? {}),
						active: { ...base.health_checks.active, ...(c.health_checks?.active ?? {}) },
						passive: { ...base.health_checks.passive, ...(c.health_checks?.passive ?? {}) },
					},
				},
			};
		}
		case "static_response": {
			const c = (r.handler_config ?? {}) as Partial<StaticResponseConfig>;
			return { ...r, handler_config: { ...defaultStaticResponseConfig, ...c } };
		}
		case "redirect": {
			const c = (r.handler_config ?? {}) as Partial<RedirectConfig>;
			return { ...r, handler_config: { ...defaultRedirectConfig, ...c } };
		}
		case "file_server": {
			const c = (r.handler_config ?? {}) as Partial<FileServerConfig>;
			return { ...r, handler_config: { ...defaultFileServerConfig, ...c } };
		}
		case "error": {
			const c = (r.handler_config ?? {}) as Partial<ErrorConfig>;
			return { ...r, handler_config: { ...defaultErrorConfig, ...c } };
		}
		default:
			return r;
	}
}

export type RuleCardKind = "domain" | "subdomain" | "path";

export interface RuleCardSavePayload {
	certificateSource?: CertificateSource;
	rule: UpdateRuleRequest;
	toggles: DomainToggles;
	pathMatch?: PathMatch;
	matchValue?: string;
	methodMatch?: HttpMethod[];
	hasOverrides?: boolean;
}

interface RuleCardProps {
	certificateSource?: CertificateSource;
	kind: RuleCardKind;
	hostLabel: string;
	rule: Rule;
	toggles: DomainToggles;
	parentToggles?: DomainToggles;
	pathMatch?: PathMatch;
	matchValue?: string;
	methodMatch?: HttpMethod[];
	hasOverrides?: boolean;
	enabled?: boolean;
	parentEnabled?: boolean;
	ruleEnabled?: boolean;
	saving: boolean;
	ariaLabel?: string;
	idPrefix: string;
	domainName?: string;
	deleteLabel?: string;
	enableLabel?: string;
	disableLabel?: string;
	enableRuleLabel?: string;
	disableRuleLabel?: string;
	mode?: "view" | "create";
	onSave: (payload: RuleCardSavePayload) => Promise<void>;
	onToggleEnabled?: (enabled: boolean) => void;
	onToggleRuleEnabled?: (enabled: boolean) => void;
	onDelete?: () => Promise<boolean>;
	onCancel?: () => void;
}

export default function RuleCard({
	certificateSource = "automatic",
	kind,
	hostLabel,
	rule,
	toggles,
	parentToggles,
	pathMatch,
	matchValue,
	methodMatch,
	hasOverrides,
	enabled,
	parentEnabled,
	ruleEnabled,
	saving,
	ariaLabel,
	idPrefix,
	domainName,
	deleteLabel,
	enableLabel,
	disableLabel,
	enableRuleLabel,
	disableRuleLabel,
	mode = "view",
	onSave,
	onToggleEnabled,
	onToggleRuleEnabled,
	onDelete,
	onCancel,
}: RuleCardProps) {
	const formId = useId();
	const isPath = kind === "path";
	const isCreate = mode === "create";
	const parentLocked = parentEnabled === false;
	const wrapperOff = enabled === false;
	const ruleOff = ruleEnabled === false;
	const showEnableToggle =
		!isCreate && kind !== "domain" && enabled !== undefined && !!onToggleEnabled;
	const showRuleToggle =
		!isCreate && rule.handler_type !== "none" && ruleEnabled !== undefined && !!onToggleRuleEnabled;
	const showDelete = !isCreate && kind !== "domain" && !!onDelete;

	const errorMessageForRule = (r: Rule): string | undefined =>
		r.handler_type === "error" ? (r.handler_config as ErrorConfig).message : undefined;

	const [editing, setEditing] = useState(isCreate);
	const [editedCertificateSource, setEditedCertificateSource] = useState(certificateSource);
	const [editedRule, setEditedRule] = useState<Rule>(normalizeRule(rule));
	const [editedToggles, setEditedToggles] = useState<DomainToggles>(normalizeToggles(toggles));
	const [editedPathMatch, setEditedPathMatch] = useState<PathMatch>(pathMatch ?? "prefix");
	const [editedMatchValue, setEditedMatchValue] = useState<string>(matchValue ?? "");
	const [editedMethodMatch, setEditedMethodMatch] = useState<HttpMethod[]>(methodMatch ?? []);
	const [editedHasOverrides, setEditedHasOverrides] = useState<boolean>(!!hasOverrides);
	const [savingEdit, setSavingEdit] = useState(false);
	const [formError, setFormError] = useState<string | null>(null);
	const changePath = (match: PathMatch, value: string) => {
		setEditedRule((prev) => ({
			...prev,
			rewrite: moveStripPrefix(
				prev.rewrite,
				pathPrefix(editedPathMatch, editedMatchValue),
				pathPrefix(match, value),
			),
		}));
		setEditedPathMatch(match);
		setEditedMatchValue(value);
	};

	const seedFromProps = () => {
		setEditedCertificateSource(certificateSource);
		setEditedRule(normalizeRule(rule));
		setEditedToggles(normalizeToggles(toggles));
		setEditedPathMatch(pathMatch ?? "prefix");
		setEditedMatchValue(matchValue ?? "");
		setEditedMethodMatch(methodMatch ?? []);
		setEditedHasOverrides(!!hasOverrides);
		setFormError(null);
	};

	const handleStartEdit = () => {
		seedFromProps();
		setEditing(true);
	};

	const handleCancel = () => {
		if (isCreate) {
			onCancel?.();
			return;
		}
		setEditing(false);
	};

	async function handleSave() {
		if (isPath && !editedMatchValue.trim()) {
			setFormError("Path value is required");
			return;
		}
		const ruleError = validateRule(editedRule);
		if (ruleError) {
			setFormError(ruleError);
			return;
		}

		setFormError(null);
		setSavingEdit(true);
		try {
			await onSave({
				...(!isPath ? { certificateSource: editedCertificateSource } : {}),
				rule: {
					handler_type: editedRule.handler_type,
					handler_config: editedRule.handler_config,
					advanced_headers: editedRule.advanced_headers,
					rewrite: rewriteForHandler(editedRule.handler_type, editedRule.rewrite),
				},
				toggles: editedToggles,
				...(isPath
					? {
							pathMatch: editedPathMatch,
							matchValue: editedMatchValue.trim(),
							methodMatch: editedMethodMatch,
							hasOverrides: editedHasOverrides,
						}
					: {}),
			});
			if (!isCreate) setEditing(false);
		} catch (err) {
			setFormError(getErrorMessage(err, "Save failed"));
		} finally {
			setSavingEdit(false);
		}
	}

	const title = (
		<>
			<span className="rule-card-match">{hostLabel}</span>
			{isPath && pathMatch && (
				<span className={cn("path-match-badge", `path-match-${pathMatch}`)}>
					{pathMatchLabels[pathMatch]}
				</span>
			)}
			{isPath && methodMatch && methodMatch.length > 0 && (
				<span className="method-match-badge">{methodMatch.join(", ")}</span>
			)}
			<span className={cn("rule-card-handler-badge", `handler-${rule.handler_type}`)}>
				{handlerLabels[rule.handler_type]}
			</span>
		</>
	);

	const actions = (showEnableToggle || showRuleToggle || showDelete) && (
		<>
			{showRuleToggle && ruleEnabled !== undefined && onToggleRuleEnabled && (
				<Toggle
					value={ruleEnabled}
					onChange={onToggleRuleEnabled}
					disabled={saving || parentLocked || wrapperOff}
					title={ruleEnabled ? "Disable rule" : "Enable rule"}
					aria-label={
						ruleEnabled
							? (disableRuleLabel ?? `Disable ${kind} rule`)
							: (enableRuleLabel ?? `Enable ${kind} rule`)
					}
					stopPropagation
				/>
			)}
			{showEnableToggle && enabled !== undefined && onToggleEnabled && (
				<Toggle
					value={enabled}
					onChange={onToggleEnabled}
					disabled={saving || parentLocked}
					title={enabled ? "Disable" : "Enable"}
					aria-label={
						enabled ? (disableLabel ?? `Disable ${kind}`) : (enableLabel ?? `Enable ${kind}`)
					}
					stopPropagation
				/>
			)}
			{showDelete && onDelete && (
				<ConfirmDeleteButton
					onConfirm={onDelete}
					label={deleteLabel ?? `Delete ${kind}`}
					disabled={saving}
				/>
			)}
		</>
	);

	const togglesIdPrefix = `${idPrefix}-toggles`;
	const ruleIdPrefix = `${idPrefix}-rule`;

	const togglesForView = normalizeToggles(
		isPath ? (hasOverrides ? toggles : (parentToggles ?? toggles)) : toggles,
	);

	return (
		<CollapsibleCard
			title={title}
			actions={actions || undefined}
			disabled={(wrapperOff || ruleOff) && !editing}
			forceExpanded={editing}
			ariaLabel={ariaLabel ?? hostLabel}
		>
			<div className="rule-card-body">
				{editing ? (
					<>
						{!isPath && (
							<CertificateSourceField
								value={editedCertificateSource}
								onChange={setEditedCertificateSource}
								disabled={savingEdit || saving}
							/>
						)}
						{isPath && (
							<div className="rule-card-section">
								<h4 className="rule-card-section-title">Path</h4>
								<div className="form-row">
									<div className="form-field">
										<label htmlFor={`path-match-${formId}`}>Path Match</label>
										<select
											id={`path-match-${formId}`}
											value={editedPathMatch}
											onChange={(e) => changePath(e.target.value as PathMatch, editedMatchValue)}
											disabled={savingEdit}
										>
											{pathMatchOptions.map((o) => (
												<option key={o.value} value={o.value}>
													{o.label}
												</option>
											))}
										</select>
									</div>
									<div className="form-field">
										<label htmlFor={`path-value-${formId}`}>Path</label>
										<input
											id={`path-value-${formId}`}
											type="text"
											placeholder="/api/*"
											value={editedMatchValue}
											onChange={(e) => changePath(editedPathMatch, e.target.value)}
											maxLength={253}
											required
											disabled={savingEdit}
										/>
										{pathMatchWarning(editedPathMatch, editedMatchValue) && (
											<span className="field-warning">
												{pathMatchWarning(editedPathMatch, editedMatchValue)}
											</span>
										)}
									</div>
								</div>
								<div className="form-row">
									<div className="form-field">
										<span className="form-label">Methods</span>
										<Toggle
											options={httpMethodOptions}
											value={editedMethodMatch}
											onChange={setEditedMethodMatch}
											aria-label="HTTP methods"
										/>
										{editedMethodMatch.length === 0 && (
											<span className="field-hint">All methods</span>
										)}
									</div>
								</div>
							</div>
						)}

						<div className="rule-card-section">
							<h4 className="rule-card-section-title">Rule</h4>
							<RuleEditor
								prefix={isPath ? pathPrefix(editedPathMatch, editedMatchValue) : undefined}
								disabled={savingEdit || saving}
								allowNone={!isPath}
								value={editedRule}
								onChange={setEditedRule}
								idPrefix={ruleIdPrefix}
							/>
						</div>

						<div className="rule-card-section">
							<div className="rule-card-section-heading-row">
								<h4 className="rule-card-section-title">Toggles</h4>
								{isPath && (
									<label className="rule-card-overrides-switch">
										<input
											type="checkbox"
											checked={editedHasOverrides}
											onChange={(e) => {
												const next = e.target.checked;
												setEditedHasOverrides(next);
												if (next && !hasOverrides) {
													setEditedToggles(normalizeToggles(parentToggles));
												}
											}}
											disabled={savingEdit}
										/>
										<span>Override parent toggles</span>
									</label>
								)}
							</div>
							{isPath && !editedHasOverrides ? (
								<div className="rule-card-detail-empty">
									Inherits parent toggles. Enable override to customize.
								</div>
							) : (
								<DomainToggleGrid
									toggles={editedToggles}
									onUpdate={(key, value) => setEditedToggles((prev) => ({ ...prev, [key]: value }))}
									idPrefix={togglesIdPrefix}
									domain={domainName ?? hostLabel}
									errorMessage={errorMessageForRule(editedRule)}
									isPath={isPath}
								/>
							)}
						</div>

						{formError && (
							<div className="inline-error" role="alert">
								{formError}
							</div>
						)}

						<div className="form-row form-actions">
							<button
								type="button"
								className="btn btn-ghost"
								onClick={handleCancel}
								disabled={savingEdit}
							>
								Cancel
							</button>
							<button
								type="button"
								className="btn btn-primary"
								onClick={handleSave}
								disabled={savingEdit}
							>
								{savingEdit ? "Saving..." : "Save"}
							</button>
						</div>
					</>
				) : (
					<>
						{!isPath && (
							<div className="rule-card-section">
								<h4 className="rule-card-section-title">Certificate source</h4>
								<span>{certificateSource === "internal" ? "Internal CA" : "Automatic"}</span>
							</div>
						)}
						<div className="rule-card-section">
							<h4 className="rule-card-section-title">Rule</h4>
							<RuleDetails rule={normalizeRule(rule)} />
						</div>

						<div className="rule-card-section">
							<h4 className="rule-card-section-title">Toggles</h4>
							{isPath && !hasOverrides ? (
								<div className="rule-card-detail-empty">Inherits parent toggles.</div>
							) : (
								<DomainToggleGrid
									toggles={togglesForView}
									onUpdate={() => {}}
									idPrefix={togglesIdPrefix}
									domain={domainName ?? hostLabel}
									disabled
									errorMessage={errorMessageForRule(rule)}
									isPath={isPath}
								/>
							)}
						</div>

						<div className="form-row form-actions">
							<button
								type="button"
								className="btn btn-primary"
								onClick={handleStartEdit}
								disabled={saving}
							>
								Edit
							</button>
						</div>
					</>
				)}
			</div>
		</CollapsibleCard>
	);
}
