import { useState } from "react";

import { cn } from "cn";

import { useAvaliarResposta } from "../../api/caco";
import { IconeChat } from "../icones";

const botao =
  "inline-flex items-center rounded px-1.5 py-0.5 text-xs text-muted-foreground hover:bg-muted hover:text-foreground";

// 👍/👎 discretos abaixo da resposta do Caco; o 👎 pede "o que errou?" e vira correção na memória dele
export function AvaliarResposta({ id }: { id: string }) {
  const avaliar = useAvaliarResposta();
  const [nota, setNota] = useState<1 | -1 | null>(null);
  const [aberto, setAberto] = useState(false);
  const [motivo, setMotivo] = useState("");

  function enviar(n: 1 | -1, m?: string) {
    avaliar.mutate({ id, nota: n, motivo: m }, { onSuccess: () => setNota(n) });
  }

  return (
    <div className="mt-1 inline-flex flex-col gap-1">
      <div className="inline-flex items-center gap-0.5">
        <button
          type="button"
          aria-label="Boa resposta"
          aria-pressed={nota === 1}
          disabled={avaliar.isPending}
          onClick={() => {
            setAberto(false);
            enviar(1);
          }}
          className={cn(botao, nota === 1 && "text-foreground")}
        >
          <IconeChat nome="gostei" classe="size-3.5" />
        </button>
        <button
          type="button"
          aria-label="Resposta errada"
          aria-pressed={nota === -1}
          disabled={avaliar.isPending}
          onClick={() => setAberto((v) => !v)}
          className={cn(botao, nota === -1 && "text-foreground")}
        >
          <IconeChat nome="naoGostei" classe="size-3.5" />
        </button>
        {avaliar.isError && <span className="text-xs text-destructive">Não deu para salvar</span>}
        {nota !== null && !aberto && <span className="text-xs text-muted-foreground">Obrigado</span>}
      </div>
      {aberto && (
        <form
          className="flex items-center gap-1"
          onSubmit={(e) => {
            e.preventDefault();
            enviar(-1, motivo.trim() || undefined);
            setAberto(false);
          }}
        >
          <input
            autoFocus
            value={motivo}
            maxLength={300}
            onChange={(e) => setMotivo(e.target.value)}
            placeholder="O que errou?"
            aria-label="O que errou?"
            className="h-7 w-64 rounded border bg-background px-2 text-xs"
          />
          <button type="submit" disabled={avaliar.isPending} className={botao}>
            Enviar
          </button>
        </form>
      )}
    </div>
  );
}
