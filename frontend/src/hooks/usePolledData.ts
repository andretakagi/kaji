import { type SetStateAction, useCallback, useEffect, useRef, useState } from "react";
import { POLL_INTERVAL } from "../api";
import { deepEqual } from "../deepEqual";
import { getErrorMessage } from "../utils/getErrorMessage";

interface UsePolledDataOptions<T> {
	fetcher: (signal?: AbortSignal) => Promise<T>;
	initialData: T;
	errorPrefix: string;
	enabled?: boolean;
	resourceKey?: string;
}

export function usePolledData<T>({
	fetcher,
	initialData,
	errorPrefix,
	enabled = true,
	resourceKey,
}: UsePolledDataOptions<T>) {
	const [data, setDataState] = useState<T>(initialData);
	const [loading, setLoading] = useState(true);
	const [error, setError] = useState("");
	const fetcherRef = useRef(fetcher);
	fetcherRef.current = fetcher;
	const initialRef = useRef(initialData);
	initialRef.current = initialData;
	const requestRef = useRef<AbortController | null>(null);
	const activeRef = useRef(false);
	const resourceRef = useRef(resourceKey);

	const invalidate = useCallback(() => {
		requestRef.current?.abort();
		requestRef.current = null;
	}, []);

	const setData = useCallback(
		(next: SetStateAction<T>) => {
			invalidate();
			setDataState(next);
			setLoading(false);
		},
		[invalidate],
	);

	const load = useCallback(
		async (replace = true) => {
			if (!activeRef.current || (!replace && requestRef.current)) return;
			invalidate();
			const controller = new AbortController();
			requestRef.current = controller;
			try {
				const result = await fetcherRef.current(controller.signal);
				if (controller.signal.aborted) return;
				setError("");
				setDataState((prev) => {
					if (deepEqual(prev, result)) return prev;
					return result;
				});
			} catch (err) {
				if (!controller.signal.aborted) setError(getErrorMessage(err, errorPrefix));
			} finally {
				if (!controller.signal.aborted) {
					requestRef.current = null;
					setLoading(false);
				}
			}
		},
		[errorPrefix, invalidate],
	);

	useEffect(() => {
		activeRef.current = enabled;
		if (resourceRef.current !== resourceKey) {
			resourceRef.current = resourceKey;
			setDataState(initialRef.current);
		}
		setLoading(enabled);
		setError("");
		if (!enabled) return;
		load();
		const id = setInterval(() => load(false), POLL_INTERVAL);
		return () => {
			activeRef.current = false;
			clearInterval(id);
			invalidate();
		};
	}, [load, enabled, resourceKey, invalidate]);
	const reload = useCallback(() => load(), [load]);

	return { data, setData, loading, error, setError, reload } as const;
}
