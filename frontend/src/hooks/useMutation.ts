import { useState } from "react";

export function useMutation() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<Error | null>(null);

  async function submit(action: () => Promise<void>) {
    setError(null);
    setBusy(true);
    try {
      await action();
    } catch (error) {
      setError(
        error instanceof Error
          ? error
          : new Error("The request could not be completed."),
      );
    } finally {
      setBusy(false);
    }
  }

  return { busy, error, setError, submit };
}
