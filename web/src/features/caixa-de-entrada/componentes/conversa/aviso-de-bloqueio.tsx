import { Button } from "@/ui/button";

import type { Bloqueio, Pedido } from "./use-envio-da-conversa";

function oQueVai(pedido: Pedido): string {
  if (pedido.tipo === "midia") return pedido.voz ? "um áudio" : "um arquivo";
  return pedido.texto;
}

// a caixa fica livre, mas o cliente pediu para parar: enviar exige confirmar (spec 008, cenário 6)
export function AvisoDeBloqueio({ bloqueio }: { bloqueio: Bloqueio }) {
  const { pendente, confirmar, cancelar } = bloqueio;
  return (
    <div role="alert" className="space-y-2 px-2 pb-2 text-sm text-atencao">
      <p className="font-medium">
        Este cliente pediu para não receber mensagens
      </p>
      {pendente !== null && (
        <div className="space-y-2">
          <p className="line-clamp-2 text-texto-2">
            Para enviar: {oQueVai(pendente)}
          </p>
          <div className="flex gap-2">
            <Button onClick={confirmar}>Enviar mesmo assim</Button>
            <Button variante="fantasma" onClick={cancelar}>
              Cancelar
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
