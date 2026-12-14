import { useState } from "react";

import { Button } from "@/ui/button";

import type { Pasta } from "../api/pasta";
import { AbaAnexosEBarema } from "./aba-anexos-e-barema";
import { CabecalhoDaDemanda } from "./cabecalho-da-demanda";
import { CampoQueGrava } from "./campo-que-grava";
import type { DaRota } from "./da-rota";
import { Icone } from "./icones";
import { MaisDetalhes, type Aba } from "./mais-detalhes";
import { PropriedadesDaPasta } from "./propriedades-da-pasta";
import { ProximoPasso, type Acao } from "./proximo-passo";

interface Props {
  pasta: Pasta;
  aoVoltar: () => void;
  daRota: Omit<DaRota, "conversa">;
}

const rolarAte = (id: string) =>
  document
    .getElementById(id)
    ?.scrollIntoView({ behavior: "smooth", block: "start" });

// a pasta como o detalhe de uma tarefa: título, próximo passo, propriedades, descrição, documentos
// e as abas embaixo (spec 074, cenários 1 a 6)
export function DemandaDoCliente({ pasta, aoVoltar, daRota }: Props) {
  const [aba, setAba] = useState<Aba>("Processos");
  const Escanear = daRota.escanear;
  const aoIr = (acao: Acao) => {
    if (acao === "documentos") return rolarAte("documentos-da-pasta");
    setAba("Processos");
    rolarAte("abas-da-pasta");
  };
  return (
    <div className="mx-auto max-w-4xl space-y-6">
      <Button
        variante="fantasma"
        className="-ml-2 h-8 gap-1.5"
        onClick={aoVoltar}
      >
        <Icone nome="anterior" /> Voltar para a lista de clientes
      </Button>
      <CabecalhoDaDemanda key={pasta.id} pasta={pasta} />
      <ProximoPasso pasta={pasta} aoIr={aoIr} />
      <PropriedadesDaPasta
        pasta={pasta}
        aoAbrirProcesso={daRota.aoAbrirProcesso}
      />
      <CampoQueGrava
        pasta={pasta}
        campo="descricao"
        rotulo="Descrição"
        descricao
      />
      <div id="documentos-da-pasta" className="scroll-mt-4">
        <AbaAnexosEBarema
          pastaId={pasta.id}
          escanear={(aoFechar) => (
            <Escanear pasta={pasta} aoFechar={aoFechar} />
          )}
        />
      </div>
      <MaisDetalhes pasta={pasta} aba={aba} aoTrocar={setAba} {...daRota} />
    </div>
  );
}
