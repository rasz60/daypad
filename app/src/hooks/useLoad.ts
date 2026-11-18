import { useCallback, useEffect, useRef, useState } from 'react';

interface LoadState<T> {
  data: T | undefined;
  loading: boolean;
  error: string;
  reload: () => Promise<void>;
}

/** 값을 불러오고 deps 가 바뀌면 다시 부른다. 늦게 온 이전 응답은 버린다 */
export const useLoad = <T,>(fn: () => Promise<T>, deps: React.DependencyList): LoadState<T> => {
  const [data, setData] = useState<T | undefined>(undefined);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string>('');
  const seq = useRef<number>(0);

  const reload = useCallback(async (): Promise<void> => {
    const mine = ++seq.current;
    setLoading(true);
    try {
      const value = await fn();
      if (mine === seq.current) {
        setData(value);
        setError('');
      }
    } catch (err) {
      if (mine === seq.current) setError(err instanceof Error ? err.message : '불러오지 못했어요.');
    } finally {
      if (mine === seq.current) setLoading(false);
    }
  }, deps); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    void reload();
  }, [reload]);

  return { data, loading, error, reload };
};
