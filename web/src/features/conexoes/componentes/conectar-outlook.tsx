import { useEffect, useRef } from "react";

import { Button } from "@/ui/button";

import { useConectarOutlook, useSituacaoDoOutlook } from "../api/conexoes";

// aberto pelo botão "Conectar Outlook" da linha: pede o código uma vez ao montar
export function ConectarOutlook() {
  const conectar = useConectarOutlook();
  const situacao = useSituacaoDoOutlook(conectar.isSuccess);
  const dados = situacao.data ?? conectar.data;
  const { mutate } = conectar;
  const pediu = useRef(false);
  useEffect(() => {
    if (pediu.current) return;
    pediu.current = true;
    mutate();
  }, [mutate]);

  if (dados === undefined) {
    if (conectar.isError) {
      return (
        <div className="space-y-2">
          <p role="alert" className="text-sm text-atencao">
            Não foi possível pedir o código à Microsoft.
          </p>
          <Button onClick={() => mutate()}>Pedir código de novo</Button>
        </div>
      );
    }
    return <p className="text-sm text-muted-foreground">Pedindo o código à Microsoft…</p>;
  }
  return <PorSituacao dados={dados} aoGerar={() => conectar.mutate()} />;
}

type Dados = NonNullable<ReturnType<typeof useConectarOutlook>["data"]>;

function PorSituacao({ dados, aoGerar }: { dados: Dados; aoGerar: () => void }) {
  if (dados.situacao === "conectado") {
    return (
      <p role="status" className="text-sm">
        Outlook conectado{dados.email ? ` (${dados.email})` : ""}.
      </p>
    );
  }
  if (dados.situacao === "vencido" || dados.situacao === "erro") {
    return (
      <div className="space-y-2">
        <p role="alert" className="text-sm text-atencao">
          {dados.situacao === "vencido" ? "O código venceu." : "A Microsoft recusou o login."}
        </p>
        <Button onClick={() => aoGerar()}>Gerar novo código</Button>
      </div>
    );
  }
  return (
    <div className="space-y-2" aria-live="polite">
      <p className="text-sm">Digite este código na página da Microsoft:</p>
      <p className="font-mono text-3xl font-semibold tracking-widest">{dados.codigo}</p>
      {dados.link !== undefined && (
        <a
          href={dados.link}
          target="_blank"
          rel="noreferrer"
          className="text-sm underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          Abrir página da Microsoft
        </a>
      )}
      <p className="text-xs text-muted-foreground">Aguardando você entrar…</p>
    </div>
  );
}
