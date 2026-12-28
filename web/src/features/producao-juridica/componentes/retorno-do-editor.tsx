import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import type { Salvamento } from "./use-salvamento-automatico";

export function AvisoDeFaltando({ faltando }: { faltando?: number }) {
  if (faltando === undefined || faltando === 0) return null;
  return (
    <p role="status" className="rounded-md bg-atencao-fundo px-3 py-2 text-xs">
      {faltando === 1 ? "1 campo ficou" : `${faltando} campos ficaram`} sem dado, entre colchetes.
      Revise e complete antes de finalizar.
    </p>
  );
}

// a marca vem do servidor, no ponto em que a IA parou; o aviso some quando a pessoa completa e apaga a marca
export function AvisoDeIncompleto({ conteudo }: { conteudo: string }) {
  if (!conteudo.includes("[TEXTO INCOMPLETO")) return null;
  return (
    <p role="alert" className="rounded-md bg-atencao-fundo px-3 py-2 text-xs">
      A IA parou antes do fim deste documento. Complete a partir da marca [TEXTO INCOMPLETO] e apague
      a marca antes de usar.
    </p>
  );
}

interface RetornoProps {
  salvamento: Salvamento;
  aoRecarregar: () => void;
  // só depois que a pessoa tentou fechar e o texto não foi gravado
  aoFecharSemSalvar?: () => void;
}

export function Retorno({ salvamento: e, aoRecarregar, aoFecharSemSalvar }: RetornoProps) {
  const semSalvar = aoFecharSemSalvar && (
    <Button variante="contorno" className="h-8" onClick={aoFecharSemSalvar}>
      Fechar sem salvar
    </Button>
  );
  if (e.salvar.isError && ehStatus(e.salvar.error, 409)) {
    return (
      <div
        role="alert"
        className="mt-3 flex flex-wrap items-center gap-3 text-sm text-destructive print:hidden"
      >
        O documento mudou em outra tela, recarregue. O que você digitou depois do último salvamento
        se perde.
        <Button variante="contorno" className="h-8" onClick={aoRecarregar}>
          Recarregar documento
        </Button>
        {semSalvar}
      </div>
    );
  }
  if (e.salvar.isError) {
    return (
      <div
        role="alert"
        className="mt-3 flex flex-wrap items-center gap-3 text-sm text-destructive print:hidden"
      >
        {semSalvar
          ? "Não foi possível salvar, por isso a peça continua aberta."
          : "Não foi possível salvar. Ao editar de novo, o salvamento tenta outra vez."}
        {semSalvar}
      </div>
    );
  }
  return (
    <p role="status" className="mt-3 min-h-5 text-sm text-muted-foreground print:hidden">
      {situacaoDe(e)}
    </p>
  );
}

function situacaoDe(e: Salvamento): string {
  if (e.salvar.isPending) return "Salvando…";
  if (e.pendente) return "Alterações não salvas";
  return e.salvoAs ? `Salvo às ${e.salvoAs}` : "";
}
