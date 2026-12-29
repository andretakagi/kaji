import { useCallback, useRef, useState } from "react";
import type {
	CertificateSource,
	CreateDomainFullRequest,
	Domain,
	DomainToggles,
	HandlerConfigValue,
	HandlerType,
	HttpMethod,
	PathMatch,
	RewriteConfig,
} from "../../types/domain";
import { defaultDomainToggles, defaultReverseProxyConfig } from "../../types/domain";
import { getErrorMessage } from "../../utils/getErrorMessage";
import { validateDomain } from "../../utils/validate";
import { parseUrl } from "./parseUrl";
import { buildCreateRequest } from "./request";
import type { HandlerSelection, WizardData, WizardPath, WizardSubdomain } from "./types";
import {
	isSupportedHandler,
	validateHandlerConfig,
	validateRuleRewrite,
	validateToggles,
} from "./validation";

export function useWizardDraft(
	onCreate: (req: CreateDomainFullRequest) => Promise<void>,
	existingDomains: Domain[],
) {
	const pathKeyRef = useRef(0);
	const subKeyRef = useRef(0);
	const [step, setStep] = useState(0);
	const [highestStep, setHighestStep] = useState(0);
	const [submitting, setSubmitting] = useState(false);
	const [error, setError] = useState("");
	const [urlInput, setUrlInput] = useState("");

	const [data, setData] = useState<WizardData>({
		certificateSource: "automatic",
		name: "",
		toggles: { ...defaultDomainToggles },
		rootRule: {
			handlerType: "none",
			handlerConfig: { ...defaultReverseProxyConfig },
			rewrite: null,
		},
		subdomains: [],
		rootPaths: [],
	});

	const [pathFormActive, setPathFormActive] = useState(false);
	const [editingPathId, setEditingPathId] = useState<string | null>(null);
	const [pathTarget, setPathTarget] = useState("");
	const [pathMatch, setPathMatch] = useState<PathMatch>("prefix");
	const [pathMatchValue, setPathMatchValue] = useState("");
	const [methodMatch, setMethodMatch] = useState<HttpMethod[]>([]);
	const [pathHandlerType, setPathHandlerType] = useState<HandlerType>("reverse_proxy");
	const [pathHandlerConfig, setPathHandlerConfig] = useState<HandlerConfigValue>({
		...defaultReverseProxyConfig,
	});
	const [pathRewrite, setPathRewrite] = useState<RewriteConfig | null>(null);
	const [pathOverridesOpen, setPathOverridesOpen] = useState(false);
	const [pathToggleOverrides, setPathToggleOverrides] = useState<DomainToggles>({
		...defaultDomainToggles,
	});

	const [subFormActive, setSubFormActive] = useState(false);
	const [editingSubIndex, setEditingSubIndex] = useState<number | null>(null);
	const [subPrefix, setSubPrefix] = useState("");
	const [subCertificateSource, setSubCertificateSource] = useState<CertificateSource>("automatic");
	const [subHandlerType, setSubHandlerType] = useState<HandlerSelection>("none");
	const [subHandlerConfig, setSubHandlerConfig] = useState<HandlerConfigValue>({
		...defaultReverseProxyConfig,
	});
	const [subRewrite, setSubRewrite] = useState<RewriteConfig | null>(null);
	const [subTogglesOpen, setSubTogglesOpen] = useState(false);
	const [subToggles, setSubToggles] = useState<DomainToggles>({ ...defaultDomainToggles });

	const resetSubForm = useCallback(() => {
		setSubCertificateSource(data.certificateSource);
		setSubPrefix("");
		setSubHandlerType("none");
		setSubHandlerConfig({ ...defaultReverseProxyConfig });
		setSubRewrite(null);
		setSubTogglesOpen(false);
		setSubToggles({ ...data.toggles });
	}, [data.toggles, data.certificateSource]);

	const resetPathForm = useCallback(() => {
		setPathTarget("");
		setPathMatch("prefix");
		setPathMatchValue("");
		setMethodMatch([]);
		setPathHandlerType("reverse_proxy");
		setPathHandlerConfig({ ...defaultReverseProxyConfig });
		setPathRewrite(null);
		setPathOverridesOpen(false);
		setPathToggleOverrides({ ...data.toggles });
	}, [data.toggles]);

	const validateStep = (): boolean => {
		setError("");
		if (step === 0) {
			const parsed = parseUrl(urlInput);
			const domainErr = validateDomain(parsed.domain);
			if (domainErr) {
				setError(domainErr);
				return false;
			}
			const existing = existingDomains.find(
				(d) => d.name.toLowerCase() === parsed.domain.toLowerCase(),
			);
			if (existing && !parsed.subPrefix && !parsed.path) {
				setError("A domain with this name already exists");
				return false;
			}
			if (parsed.subPrefix && existing) {
				const sub = parsed.subPrefix;
				const existingSub = existing.subdomains?.some(
					(s) => s.name.toLowerCase() === sub.toLowerCase(),
				);
				if (existingSub && !parsed.path) {
					setError(`Subdomain "${parsed.subPrefix}" already exists under ${parsed.domain}`);
					return false;
				}
			}
		}
		if (step === 1) {
			const ht = data.rootRule.handlerType;
			if (!isSupportedHandler(ht)) {
				setError("This handler type is not yet supported");
				return false;
			}
			if (ht !== "none") {
				const err =
					validateHandlerConfig(ht, data.rootRule.handlerConfig) ??
					validateRuleRewrite(ht, data.rootRule.rewrite);
				if (err) {
					setError(err);
					return false;
				}
			}
			const toggleErr = validateToggles(data.toggles);
			if (toggleErr) {
				setError(toggleErr);
				return false;
			}
		}
		return true;
	};

	const goToStep = (target: number) => {
		setStep(target);
		setHighestStep((prev) => Math.max(prev, target));
	};

	const handleNext = () => {
		if (!validateStep()) return;
		setError("");

		if (step === 0) {
			const parsed = parseUrl(urlInput);
			setData((prev) => ({ ...prev, name: parsed.domain }));

			if (parsed.subPrefix && parsed.path) {
				const prefix = parsed.subPrefix;
				const pathValue = parsed.path;
				subKeyRef.current += 1;
				setData((prev) => ({
					...prev,
					name: parsed.domain,
					subdomains: prev.subdomains.some((s) => s.prefix.toLowerCase() === prefix.toLowerCase())
						? prev.subdomains
						: [
								...prev.subdomains,
								{
									key: subKeyRef.current,
									prefix,
									certificateSource: prev.certificateSource,
									rule: {
										handlerType: "none",
										handlerConfig: {},
										rewrite: null,
									},
									toggles: { ...defaultDomainToggles },
									paths: [],
								},
							],
				}));
				setPathTarget(prefix);
				setPathMatchValue(pathValue);
				setPathFormActive(true);
				goToStep(3);
			} else if (parsed.subPrefix) {
				resetSubForm();
				setSubPrefix(parsed.subPrefix);
				setSubFormActive(true);
				goToStep(2);
			} else if (parsed.path) {
				setPathTarget("");
				setPathMatchValue(parsed.path);
				setPathFormActive(true);
				goToStep(3);
			} else {
				goToStep(1);
			}
			return;
		}

		if (step === 2) {
			resetPathForm();
			setPathFormActive(false);
		}
		goToStep(step + 1);
	};

	const handleBack = () => {
		setError("");
		setStep((s) => s - 1);
	};

	const handleStepClick = (targetStep: number) => {
		if (targetStep < step || targetStep <= highestStep) {
			setError("");
			setStep(targetStep);
		}
	};

	const addPath = () => {
		setError("");
		if (!pathMatchValue.trim()) {
			setError("Path value is required");
			return;
		}
		if (!isSupportedHandler(pathHandlerType)) {
			setError("This handler type is not yet supported");
			return;
		}
		const handlerErr =
			validateHandlerConfig(pathHandlerType, pathHandlerConfig) ??
			validateRuleRewrite(pathHandlerType, pathRewrite);
		if (handlerErr) {
			setError(handlerErr);
			return;
		}
		if (pathOverridesOpen) {
			const toggleErr = validateToggles(pathToggleOverrides);
			if (toggleErr) {
				setError(toggleErr);
				return;
			}
		}

		pathKeyRef.current += 1;
		const newPath: WizardPath = {
			key: pathKeyRef.current,
			pathMatch,
			matchValue: pathMatchValue.trim(),
			methodMatch,
			handlerType: pathHandlerType,
			handlerConfig: pathHandlerConfig,
			rewrite: pathRewrite,
			toggleOverrides: pathOverridesOpen ? pathToggleOverrides : null,
		};

		if (pathTarget === "") {
			setData((prev) => ({ ...prev, rootPaths: [...prev.rootPaths, newPath] }));
		} else {
			setData((prev) => ({
				...prev,
				subdomains: prev.subdomains.map((s) =>
					s.prefix.toLowerCase() === pathTarget.toLowerCase()
						? { ...s, paths: [...s.paths, newPath] }
						: s,
				),
			}));
		}
		setPathFormActive(false);
		resetPathForm();
	};

	const removePath = (target: string, index: number) => {
		if (target === "") {
			setData((prev) => ({ ...prev, rootPaths: prev.rootPaths.filter((_, i) => i !== index) }));
		} else {
			setData((prev) => ({
				...prev,
				subdomains: prev.subdomains.map((s) =>
					s.prefix.toLowerCase() === target.toLowerCase()
						? { ...s, paths: s.paths.filter((_, i) => i !== index) }
						: s,
				),
			}));
		}
	};

	const addSubdomain = () => {
		setError("");
		const trimmed = subPrefix.trim().toLowerCase();
		if (!trimmed) {
			setError("Subdomain prefix is required");
			return;
		}
		if (!/^[a-z0-9]([a-z0-9-]*[a-z0-9])?$/i.test(trimmed)) {
			setError("Invalid subdomain prefix");
			return;
		}
		if (data.subdomains.some((s) => s.prefix.toLowerCase() === trimmed)) {
			setError(`Subdomain "${trimmed}" already added`);
			return;
		}
		if (subHandlerType !== "none") {
			const handlerErr =
				validateHandlerConfig(subHandlerType, subHandlerConfig) ??
				validateRuleRewrite(subHandlerType, subRewrite);
			if (handlerErr) {
				setError(handlerErr);
				return;
			}
		}
		if (subTogglesOpen) {
			const toggleErr = validateToggles(subToggles);
			if (toggleErr) {
				setError(toggleErr);
				return;
			}
		}
		subKeyRef.current += 1;
		const newSub: WizardSubdomain = {
			certificateSource: subCertificateSource,
			key: subKeyRef.current,
			prefix: trimmed,
			rule: {
				handlerType: subHandlerType,
				handlerConfig: subHandlerType === "none" ? {} : subHandlerConfig,
				rewrite: subRewrite,
			},
			toggles: subTogglesOpen ? subToggles : { ...data.toggles },
			paths: [],
		};
		setData((prev) => ({ ...prev, subdomains: [...prev.subdomains, newSub] }));
		setSubFormActive(false);
		resetSubForm();
	};

	const removeSubdomain = (index: number) => {
		setData((prev) => ({
			...prev,
			subdomains: prev.subdomains.filter((_, i) => i !== index),
		}));
	};

	const startEditSub = (index: number) => {
		const sub = data.subdomains[index];
		setSubCertificateSource(sub.certificateSource);
		setSubPrefix(sub.prefix);
		setSubHandlerType(sub.rule.handlerType);
		setSubHandlerConfig(sub.rule.handlerConfig);
		setSubRewrite(sub.rule.rewrite);
		setSubToggles(sub.toggles);
		setSubTogglesOpen(false);
		setEditingSubIndex(index);
		setSubFormActive(true);
	};

	const saveEditSub = () => {
		if (editingSubIndex === null) return;
		setError("");
		const trimmed = subPrefix.trim().toLowerCase();
		if (!trimmed) {
			setError("Subdomain prefix is required");
			return;
		}
		if (!/^[a-z0-9]([a-z0-9-]*[a-z0-9])?$/i.test(trimmed)) {
			setError("Invalid subdomain prefix");
			return;
		}
		const duplicate = data.subdomains.some(
			(s, i) => i !== editingSubIndex && s.prefix.toLowerCase() === trimmed,
		);
		if (duplicate) {
			setError(`Subdomain "${trimmed}" already added`);
			return;
		}
		if (subHandlerType !== "none") {
			const handlerErr =
				validateHandlerConfig(subHandlerType, subHandlerConfig) ??
				validateRuleRewrite(subHandlerType, subRewrite);
			if (handlerErr) {
				setError(handlerErr);
				return;
			}
		}
		if (subTogglesOpen) {
			const toggleErr = validateToggles(subToggles);
			if (toggleErr) {
				setError(toggleErr);
				return;
			}
		}
		setData((prev) => ({
			...prev,
			subdomains: prev.subdomains.map((s, i) =>
				i === editingSubIndex
					? {
							...s,
							prefix: trimmed,
							certificateSource: subCertificateSource,
							rule: {
								handlerType: subHandlerType,
								handlerConfig: subHandlerType === "none" ? {} : subHandlerConfig,
								rewrite: subRewrite,
							},
							toggles: subTogglesOpen ? subToggles : s.toggles,
						}
					: s,
			),
		}));
		setEditingSubIndex(null);
		setSubFormActive(false);
		resetSubForm();
	};

	const cancelEditSub = () => {
		setEditingSubIndex(null);
		setSubFormActive(false);
		resetSubForm();
	};

	const startEditPath = (target: string, index: number) => {
		const paths =
			target === ""
				? data.rootPaths
				: data.subdomains.find((s) => s.prefix.toLowerCase() === target.toLowerCase())?.paths;
		if (!paths) return;
		const path = paths[index];
		setPathTarget(target);
		setPathMatch(path.pathMatch);
		setPathMatchValue(path.matchValue);
		setMethodMatch(path.methodMatch ?? []);
		setPathHandlerType(path.handlerType);
		setPathHandlerConfig(path.handlerConfig);
		setPathRewrite(path.rewrite);
		setPathOverridesOpen(path.toggleOverrides !== null);
		setPathToggleOverrides(path.toggleOverrides ?? { ...data.toggles });
		setEditingPathId(`${target}-${index}`);
		setPathFormActive(true);
	};

	const saveEditPath = () => {
		if (editingPathId === null) return;
		setError("");
		if (!pathMatchValue.trim()) {
			setError("Path value is required");
			return;
		}
		const handlerErr =
			validateHandlerConfig(pathHandlerType, pathHandlerConfig) ??
			validateRuleRewrite(pathHandlerType, pathRewrite);
		if (handlerErr) {
			setError(handlerErr);
			return;
		}
		if (pathOverridesOpen) {
			const toggleErr = validateToggles(pathToggleOverrides);
			if (toggleErr) {
				setError(toggleErr);
				return;
			}
		}
		const parts = editingPathId.split("-");
		const editIndex = Number.parseInt(parts[parts.length - 1], 10);
		const editTarget = parts.slice(0, -1).join("-");
		const updated: WizardPath = {
			key: 0,
			pathMatch,
			matchValue: pathMatchValue.trim(),
			methodMatch,
			handlerType: pathHandlerType,
			handlerConfig: pathHandlerConfig,
			rewrite: pathRewrite,
			toggleOverrides: pathOverridesOpen ? pathToggleOverrides : null,
		};
		const targetChanged = pathTarget.toLowerCase() !== editTarget.toLowerCase();
		if (!targetChanged) {
			if (editTarget === "") {
				setData((prev) => ({
					...prev,
					rootPaths: prev.rootPaths.map((p, i) =>
						i === editIndex ? { ...updated, key: p.key } : p,
					),
				}));
			} else {
				setData((prev) => ({
					...prev,
					subdomains: prev.subdomains.map((s) =>
						s.prefix.toLowerCase() === editTarget.toLowerCase()
							? {
									...s,
									paths: s.paths.map((p, i) => (i === editIndex ? { ...updated, key: p.key } : p)),
								}
							: s,
					),
				}));
			}
		} else {
			setData((prev) => {
				const oldPaths =
					editTarget === ""
						? prev.rootPaths
						: (prev.subdomains.find((s) => s.prefix.toLowerCase() === editTarget.toLowerCase())
								?.paths ?? []);
				const original = oldPaths[editIndex];
				const moved: WizardPath = { ...updated, key: original?.key ?? 0 };

				const rootPathsAfterRemove =
					editTarget === "" ? prev.rootPaths.filter((_, i) => i !== editIndex) : prev.rootPaths;
				const subdomainsAfterRemove =
					editTarget === ""
						? prev.subdomains
						: prev.subdomains.map((s) =>
								s.prefix.toLowerCase() === editTarget.toLowerCase()
									? { ...s, paths: s.paths.filter((_, i) => i !== editIndex) }
									: s,
							);

				if (pathTarget === "") {
					return {
						...prev,
						rootPaths: [...rootPathsAfterRemove, moved],
						subdomains: subdomainsAfterRemove,
					};
				}
				return {
					...prev,
					rootPaths: rootPathsAfterRemove,
					subdomains: subdomainsAfterRemove.map((s) =>
						s.prefix.toLowerCase() === pathTarget.toLowerCase()
							? { ...s, paths: [...s.paths, moved] }
							: s,
					),
				};
			});
		}
		setEditingPathId(null);
		setPathFormActive(false);
		resetPathForm();
	};

	const cancelEditPath = () => {
		setEditingPathId(null);
		setPathFormActive(false);
		resetPathForm();
	};

	const handleSubmit = async () => {
		setSubmitting(true);
		setError("");
		try {
			const req = buildCreateRequest(data);
			await onCreate(req);
		} catch (err) {
			setError(getErrorMessage(err, "Failed to create domain"));
		} finally {
			setSubmitting(false);
		}
	};

	const allPaths: { target: string; targetLabel: string; path: WizardPath; index: number }[] = [];
	for (let i = 0; i < data.rootPaths.length; i++) {
		allPaths.push({ target: "", targetLabel: data.name, path: data.rootPaths[i], index: i });
	}
	for (const sub of data.subdomains) {
		for (let i = 0; i < sub.paths.length; i++) {
			allPaths.push({
				target: sub.prefix,
				targetLabel: `${sub.prefix}.${data.name}`,
				path: sub.paths[i],
				index: i,
			});
		}
	}

	const pathTargetOptions = [
		{ value: "", label: data.name || "Root domain" },
		...data.subdomains.map((s) => ({
			value: s.prefix,
			label: `${s.prefix}.${data.name}`,
		})),
	];

	const rootRuleSupported = isSupportedHandler(data.rootRule.handlerType);

	return {
		step,
		setStep,
		highestStep,
		submitting,
		error,
		urlInput,
		setUrlInput,
		data,
		setData,
		pathFormActive,
		setPathFormActive,
		editingPathId,
		setEditingPathId,
		pathTarget,
		setPathTarget,
		pathMatch,
		setPathMatch,
		pathMatchValue,
		setPathMatchValue,
		methodMatch,
		setMethodMatch,
		pathHandlerType,
		setPathHandlerType,
		pathHandlerConfig,
		setPathHandlerConfig,
		pathRewrite,
		setPathRewrite,
		pathOverridesOpen,
		setPathOverridesOpen,
		pathToggleOverrides,
		setPathToggleOverrides,
		subFormActive,
		setSubFormActive,
		editingSubIndex,
		setEditingSubIndex,
		subPrefix,
		subCertificateSource,
		setSubCertificateSource,
		setSubPrefix,
		subHandlerType,
		setSubHandlerType,
		subHandlerConfig,
		setSubHandlerConfig,
		subRewrite,
		setSubRewrite,
		subTogglesOpen,
		setSubTogglesOpen,
		subToggles,
		setSubToggles,
		resetSubForm,
		resetPathForm,
		goToStep,
		handleNext,
		handleBack,
		handleStepClick,
		addPath,
		removePath,
		addSubdomain,
		removeSubdomain,
		startEditSub,
		saveEditSub,
		cancelEditSub,
		startEditPath,
		saveEditPath,
		cancelEditPath,
		handleSubmit,
		allPaths,
		pathTargetOptions,
		rootRuleSupported,
		existingDomains,
	};
}

export type WizardDraft = ReturnType<typeof useWizardDraft>;
