import { SubdomainEditor } from "./SubdomainEditor";
import type { WizardDraft } from "./useWizardDraft";

export function SubdomainsStep({
	model,
}: {
	model: Pick<
		WizardDraft,
		| "data"
		| "subFormActive"
		| "setSubFormActive"
		| "editingSubIndex"
		| "setEditingSubIndex"
		| "resetSubForm"
		| "addSubdomain"
		| "removeSubdomain"
		| "startEditSub"
		| "saveEditSub"
		| "cancelEditSub"
	> &
		Parameters<typeof SubdomainEditor>[0]["model"];
}) {
	const {
		data,
		subFormActive,
		setSubFormActive,
		editingSubIndex,
		setEditingSubIndex,
		resetSubForm,
		addSubdomain,
		removeSubdomain,
		startEditSub,
		saveEditSub,
		cancelEditSub,
	} = model;
	return (
		<div className="wizard-section">
			{data.subdomains.length > 0 && (
				<div className="wizard-rule-list">
					{data.subdomains.map((sub, i) => (
						<div key={sub.key} className="wizard-editable-card">
							<button
								type="button"
								className="wizard-editable-card-header"
								onClick={() => (editingSubIndex === i ? cancelEditSub() : startEditSub(i))}
							>
								<div className="wizard-rule-summary-info">
									<span className="wizard-rule-match">
										{sub.prefix}.{data.name}
									</span>
									{sub.rule.handlerType !== "none" ? (
										<span className={`rule-card-handler-badge handler-${sub.rule.handlerType}`}>
											{sub.rule.handlerType.replace("_", " ")}
										</span>
									) : (
										<span className="rule-card-handler-badge handler-none">no handler</span>
									)}
									{sub.paths.length > 0 && (
										<span className="wizard-rule-upstream">
											{sub.paths.length} path
											{sub.paths.length !== 1 ? "s" : ""}
										</span>
									)}
								</div>
								<span className={editingSubIndex === i ? "chevron open" : "chevron"} />
							</button>
							{editingSubIndex === i && subFormActive && (
								<div className="wizard-editable-card-body">
									<SubdomainEditor model={model} editing={true} />

									<div className="wizard-rule-form-actions">
										<button
											type="button"
											className="btn btn-ghost btn-sm"
											onClick={() => {
												removeSubdomain(i);
												cancelEditSub();
											}}
										>
											Remove
										</button>
										<div className="wizard-rule-form-actions-right">
											<button type="button" className="btn btn-ghost" onClick={cancelEditSub}>
												Cancel
											</button>
											<button type="button" className="btn btn-primary" onClick={saveEditSub}>
												Save
											</button>
										</div>
									</div>
								</div>
							)}
						</div>
					))}
				</div>
			)}

			{subFormActive && editingSubIndex === null ? (
				<div className="wizard-rule-form">
					<SubdomainEditor model={model} editing={false} />

					<div className="wizard-rule-form-actions">
						<button
							type="button"
							className="btn btn-ghost"
							onClick={() => {
								setSubFormActive(false);
								resetSubForm();
							}}
						>
							Cancel
						</button>
						<button type="button" className="btn btn-primary" onClick={addSubdomain}>
							Add Subdomain
						</button>
					</div>
				</div>
			) : !subFormActive ? (
				<div className="wizard-add-rule-prompt">
					{data.subdomains.length > 0 ? (
						<button
							type="button"
							className="btn btn-ghost"
							onClick={() => {
								resetSubForm();
								setEditingSubIndex(null);
								setSubFormActive(true);
							}}
						>
							+ Add Another Subdomain
						</button>
					) : (
						<>
							<div className="wizard-add-rule-empty">
								No subdomains. Add subdomains, or skip to paths.
							</div>
							<div className="wizard-add-rule-actions">
								<button
									type="button"
									className="btn btn-primary"
									onClick={() => {
										resetSubForm();
										setEditingSubIndex(null);
										setSubFormActive(true);
									}}
								>
									Add Subdomain
								</button>
							</div>
						</>
					)}
				</div>
			) : null}
		</div>
	);
}
