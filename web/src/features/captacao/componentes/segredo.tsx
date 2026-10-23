import { useState } from "react";

import { Button } from "@/ui/button";

import { useGerarSegredo, useRemoverSegredo, type FonteDeLead } from "../api/fontes";
import { Copiavel } from "./copiavel";

export function Segredo({ fonte }: { fonte: FonteDeLead }) {
  const gerar = useGerarSegredo(fonte.id);
  const remover = useRemoverSegredo(fonte.id);
  const [confirmando, setConfirmando] = useState(false);
  const [novo, setNovo] = useState<string>();

  function gerarAgora() {
    setConfirmando(false);
    gerar.mutate(undefined, { onSuccess: setNovo });
  }
  // o segredo aparece só aqui; sair desta tela apaga da memória
  function pedir() {
    if (fonte.temSegredo && !confirmando) setConfirmando(true);
    else gerarAgora();
  }

  return (
    <section aria-label="Assinatura" className="space-y-2">
      <h3 className="text-sm font-semibold">Assinatura dos envios</h3>
      <p className="text-sm text-muted-foreground">
        {fonte.temSegredo
          ? "Envio sem assinatura válida é recusado."
          : "Sem segredo, qualquer um com a URL consegue enviar."}
      </p>
      <Avisos novo={novo} confirmando={confirmando} />
      <Botoes
        fonte={fonte}
        confirmando={confirmando}
        ocupado={gerar.isPending}
        removendo={remover.isPending}
        aoPedir={pedir}
        aoCancelar={() => setConfirmando(false)}
        aoRemover={() => remover.mutate(undefined, { onSuccess: () => setNovo(undefined) })}
      />
      {(gerar.isError || remover.isError) && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível alterar o segredo. Tente de novo.
        </p>
      )}
    </section>
  );
}

interface PropsDosBotoes {
  fonte: FonteDeLead;
  confirmando: boolean;
  ocupado: boolean;
  removendo: boolean;
  aoPedir: () => void;
  aoCancelar: () => void;
  aoRemover: () => void;
}

function Botoes(p: PropsDosBotoes) {
  const rotulo = !p.fonte.temSegredo
    ? "Gerar segredo"
    : p.confirmando
      ? "Confirmar troca"
      : "Trocar segredo";
  return (
    <div className="flex flex-wrap gap-2">
      <Button variante="contorno" disabled={p.ocupado} onClick={p.aoPedir}>
        {rotulo}
      </Button>
      {p.confirmando && (
        <Button variante="fantasma" onClick={p.aoCancelar}>
          Cancelar
        </Button>
      )}
      {p.fonte.temSegredo && !p.confirmando && (
        <Button variante="fantasma" disabled={p.removendo} onClick={p.aoRemover}>
          Remover segredo
        </Button>
      )}
    </div>
  );
}

function Avisos({ novo, confirmando }: { novo: string | undefined; confirmando: boolean }) {
  return (
    <>
      {novo !== undefined && (
        <div className="space-y-1">
          <p role="status" className="text-sm text-atencao">
            Copie agora, não aparece de novo.
          </p>
          <Copiavel rotulo="Segredo" valor={novo} />
        </div>
      )}
      {confirmando && (
        <p role="alert" className="text-sm text-atencao">
          As integrações que usam o segredo atual vão parar até receberem o novo.
        </p>
      )}
    </>
  );
}
