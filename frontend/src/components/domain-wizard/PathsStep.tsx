import type { ReverseProxyConfig } from "../../types/domain";
import { pathMatchLabels } from "../../types/domain";
import { PathEditor } from "./PathEditor";

import type { WizardDraft } from "./useWizardDraft";
import { isSupportedHandler } from "./validation";

export function PathsStep({
	model,
}: {
	model: Pick<
		WizardDraft,
		| "pathFormActive"
		| "setPathFormActive"
		| "editingPathId"
		| "setEditingPathId"
		| "pathHandlerType"
		| "resetPathForm"
		| "addPath"
		| "removePath"
		| "startEditPath"
		| "saveEditPath"
		| "cancelEditPath"
		| "allPaths"
	> &
		Parameters<typeof PathEditor>[0]["model"];
}) {
	const {
		pathFormActive,
		setPathFormActive,
		editingPathId,
		setEditingPathId,
		pathHandlerType,
		resetPathForm,
		addPath,
		removePath,
		startEditPath,
		saveEditPath,
		cancelEditPath,
		allPaths,
	} = model;
	return (
		<div className="wizard-section">
			{allPaths.length > 0 && (
				<div className="wizard-rule-list">
					{allPaths.map((entry) => {
						const entryId = `${entry.target}-${entry.index}`;
						const isEditing = editingPathId === entryId;
						return (
							<div key={`${entry.target}-${entry.path.key}`} className="wizard-editable-card">
								<button
									type="button"
									className="wizard-editable-card-header"
									onClick={() =>
										isEditing ? cancelEditPath() : startEditPath(entry.target, entry.index)
									}
								>
									<div className="wizard-rule-summary-info">
										<span className="wizard-rule-match">
											{entry.targetLabel}
											{entry.path.matchValue}
										</span>
										<span className={`path-match-badge path-match-${entry.path.pathMatch}`}>
											{pathMatchLabels[entry.path.pathMatch]}
										</span>
										<span className={`rule-card-handler-badge handler-${entry.path.handlerType}`}>
											{entry.path.handlerType.replace("_", " ")}
										</span>
										{entry.path.handlerType === "reverse_proxy" && (
											<span className="wizard-rule-upstream">
												{(entry.path.handlerConfig as ReverseProxyConfig).upstream}
											</span>
										)}
									</div>
									<span className={isEditing ? "chevron open" : "chevron"} />
								</button>
								{isEditing && pathFormActive && (
									<div className="wizard-editable-card-body">
										<PathEditor model={model} editing={true} />

										<div className="wizard-rule-form-actions">
											<button
												type="button"
												className="btn btn-ghost btn-sm"
												onClick={() => {
													removePath(entry.target, entry.index);
													cancelEditPath();
												}}
											>
												Remove
											</button>
											<div className="wizard-rule-form-actions-right">
												<button type="button" className="btn btn-ghost" onClick={cancelEditPath}>
													Cancel
												</button>
												<button
													type="button"
													className="btn btn-primary"
													onClick={saveEditPath}
													disabled={!isSupportedHandler(pathHandlerType)}
												>
													Save
												</button>
											</div>
										</div>
									</div>
								)}
							</div>
						);
					})}
				</div>
			)}

			{pathFormActive && editingPathId === null ? (
				<div className="wizard-rule-form">
					<PathEditor model={model} editing={false} />

					<div className="wizard-rule-form-actions">
						<button
							type="button"
							className="btn btn-ghost"
							onClick={() => {
								setPathFormActive(false);
								resetPathForm();
							}}
						>
							Cancel
						</button>
						<button
							type="button"
							className="btn btn-primary"
							onClick={addPath}
							disabled={!isSupportedHandler(pathHandlerType)}
						>
							Add Path
						</button>
					</div>
				</div>
			) : !pathFormActive ? (
				<div className="wizard-add-rule-prompt">
					{allPaths.length > 0 ? (
						<button
							type="button"
							className="btn btn-ghost"
							onClick={() => {
								resetPathForm();
								setEditingPathId(null);
								setPathFormActive(true);
							}}
						>
							+ Add Another Path
						</button>
					) : (
						<>
							<div className="wizard-add-rule-empty">
								No paths added yet. Add paths, or skip to review.
							</div>
							<div className="wizard-add-rule-actions">
								<button
									type="button"
									className="btn btn-primary"
									onClick={() => {
										resetPathForm();
										setEditingPathId(null);
										setPathFormActive(true);
									}}
								>
									Add Path
								</button>
							</div>
						</>
					)}
				</div>
			) : null}
		</div>
	);
}
