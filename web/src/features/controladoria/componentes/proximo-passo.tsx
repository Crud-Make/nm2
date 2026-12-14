import { useState } from "react";

import { Button } from "@/ui/button";

import { useBaremaDaPasta, type BaremaDaPasta } from "../api/barema";
import type { Pasta } from "../api/pasta";
import { JanelaDeInicio } from "./iniciar-producao";

export type Acao = "documentos" | "producao" | "processos";
interface Passo {
  frase: string;
  botao: string;
  acao: Acao;
}

// a regra da próxima providência da 031/067, em uma frase com o botão (spec 070, cenário 2)
export function proximoPasso(
  status: string,
  barema: BaremaDaPasta,
): Passo | null {
  const faltam = barema.itens
    .filter((i) => i.status === "pendente")
    .map((i) => i.rotulo);
  if (barema.total === 0) {
    return {
      frase: "Atribuir o barema de documentos",
      botao: "Abrir documentos",
      acao: "documentos",
    };
  }
  if (faltam.length > 0) {
    const lista =
      faltam.slice(0, 3).join(", ") + (faltam.length > 3 ? "…" : "");
    return {
      frase: `Completar documentação — faltam ${faltam.length}: ${lista}`,
      botao: "Abrir documentos",
      acao: "documentos",
    };
  }
  if (status === "falta_documento" || status === "em_andamento") {
    return {
      frase: "Documentação completa",
      botao: "Iniciar Produção Jurídica",
      acao: "producao",
    };
  }
  if (status === "pronto_para_protocolo") {
    return {
      frase: "Pronto para protocolo",
      botao: "Protocolar",
      acao: "processos",
    };
  }
  if (status === "feito_protocolo") {
    return {
      frase: "Protocolado",
      botao: "Acompanhar o processo",
      acao: "processos",
    };
  }
  return null;
}

export function ProximoPasso({
  pasta,
  aoIr,
}: {
  pasta: Pasta;
  aoIr: (a: Acao) => void;
}) {
  const barema = useBaremaDaPasta(pasta.id);
  const [producao, setProducao] = useState(false);
  if (barema.isPending || barema.isError) return null;
  const passo = proximoPasso(pasta.status, barema.data);
  if (passo === null) return null;
  return (
    <section
      aria-label="Próximo passo"
      className="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-muted/40 px-3 py-2"
    >
      <p className="min-w-0 text-sm">
        <span className="text-muted-foreground">Próximo passo: </span>
        {passo.frase}
      </p>
      <Button
        className="h-8"
        onClick={() =>
          passo.acao === "producao" ? setProducao(true) : aoIr(passo.acao)
        }
      >
        {passo.botao}
      </Button>
      {producao && (
        <JanelaDeInicio
          pasta={pasta}
          aoFechar={() => setProducao(false)}
          aoCriar={() => setProducao(false)}
        />
      )}
    </section>
  );
}
