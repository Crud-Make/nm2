import { useState } from "react";

import type { ConversaResumo } from "@/api/tipos";
import { Button } from "@/ui/button";

import { useDesbloquearCliente } from "../../api/bloqueio";

// só o admin vê; pede confirmação porque volta a liberar mensagens e fica registrado
export function Desbloquear({ conversa }: { conversa: ConversaResumo }) {
  const [confirmando, setConfirmando] = useState(false);
  const desbloquear = useDesbloquearCliente(conversa.id, conversa.contato.id);
  if (!confirmando) {
    return (
      <Button variante="contorno" onClick={() => setConfirmando(true)}>
        Desbloquear cliente
      </Button>
    );
  }
  return (
    <div className="flex flex-wrap items-center justify-end gap-2">
      {desbloquear.isError ? (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível desbloquear. Tente de novo.
        </p>
      ) : (
        <p className="max-w-56 text-xs text-texto-2">
          O cliente voltará a receber mensagens. Fica registrado que foi você.
        </p>
      )}
      <Button
        disabled={desbloquear.isPending}
        onClick={() => desbloquear.mutate()}
      >
        {desbloquear.isPending ? "Desbloqueando…" : "Confirmar desbloqueio"}
      </Button>
      <Button variante="fantasma" onClick={() => setConfirmando(false)}>
        Cancelar
      </Button>
    </div>
  );
}
