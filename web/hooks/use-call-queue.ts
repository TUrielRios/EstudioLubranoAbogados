import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect, useRef, useState } from "react";
import { toast } from "sonner";

import { finishCall, getNextContact } from "@/services/calls";
import { ApiError } from "@/types/api";
import type { CallResultado, NextContactResponse } from "@/types/call";

// Encapsulates the whole "cola inteligente" flow: pull the next contact,
// track call duration, and submit the outcome — so the page component only
// wires this to the UI instead of owning the state machine itself.
export function useCallQueue() {
  const [current, setCurrent] = useState<NextContactResponse | null>(null);
  const [elapsedSeconds, setElapsedSeconds] = useState(0);
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const queryClient = useQueryClient();

  const stopTimer = useCallback(() => {
    if (timerRef.current) clearInterval(timerRef.current);
    timerRef.current = null;
  }, []);

  useEffect(() => stopTimer, [stopTimer]);

  const nextMutation = useMutation({
    mutationFn: getNextContact,
    onSuccess: (res) => {
      setCurrent(res);
      setElapsedSeconds(0);
      stopTimer();
      timerRef.current = setInterval(() => {
        setElapsedSeconds((s) => s + 1);
      }, 1000);
    },
    onError: (err) => {
      setCurrent(null);
      toast.info(
        err instanceof ApiError
          ? err.message
          : "No hay más contactos en la cola",
      );
    },
  });

  const finishMutation = useMutation({
    mutationFn: ({
      resultado,
      observaciones,
    }: {
      resultado: CallResultado;
      observaciones: string;
    }) =>
      finishCall(current!.call_id, resultado, observaciones, elapsedSeconds),
    onSuccess: () => {
      stopTimer();
      setCurrent(null);
      queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      nextMutation.mutate();
    },
    onError: (err) =>
      toast.error(
        err instanceof ApiError ? err.message : "No se pudo registrar la llamada",
      ),
  });

  return {
    current,
    elapsedSeconds,
    fetchNext: nextMutation.mutate,
    isFetchingNext: nextMutation.isPending,
    finish: finishMutation.mutate,
    isFinishing: finishMutation.isPending,
  };
}
