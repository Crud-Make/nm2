import { useEffect, useState } from "react";

import { Button } from "@/ui/button";

import type { Pasta } from "../api/pasta";
import { CabecalhoDaDemanda } from "./cabecalho-da-demanda";
import { CampoQueGrava } from "./campo-que-grava";
import type { DaRota } from "./da-rota";
import { BotaoDoCaco } from "./caco-da-controladoria";
import { Icone } from "./icones";
import { ImportarClickUp } from "./importar-clickup";
import { ListaDeAnexos } from "./lista-de-anexos";
import { MaisDetalhes, type Aba } from "./mais-detalhes";
import { PropriedadesDaPasta } from "./propriedades-da-pasta";
import { ProximoPasso, type Acao } from "./proximo-passo";

interface Props {
  pasta: Pasta;
  aoVoltar: () => void;
  daRota: Omit<DaRota, "conversa">;
  // ?aba= da rota (spec 096): a pasta abre direto nessa aba, rolada até ela
  abaInicial?: Aba | null;
}

const rolarAte = (id: string) =>
  document
    .getElementById(id)
    ?.scrollIntoView?.({ behavior: "smooth", block: "start" });

function useAbaInicial(inicial: Aba | null) {
  const estado = useState<Aba | null>(inicial);
  useEffect(() => {
    if (inicial !== null) rolarAte("abas-da-pasta");
  }, [inicial]);
  return estado;
}

// voltar à esquerda e as ações à direita, numa linha só (spec 098)
function TopoDaDemanda({ pasta, aoVoltar, daRota }: Omit<Props, "abaInicial">) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-2">
      <Button
        variante="fantasma"
        className="-ml-2 h-7 gap-1.5 px-2 text-xs"
        onClick={aoVoltar}
      >
        <Icone nome="anterior" /> Voltar para a lista de clientes
      </Button>
      <span className="flex items-center gap-2">
        {daRota.admin && <ImportarClickUp pastaId={pasta.id} />}
        <BotaoDoCaco chat={daRota.caco(pasta.id)} />
      </span>
    </div>
  );
}

// a pasta como o detalhe de uma tarefa: título, próximo passo, propriedades, descrição, documentos
// e o resto fechado em "Mais detalhes" (spec 074, cenários 1 a 6; Thiago, 14/12)
export function DemandaDoCliente({
  pasta,
  aoVoltar,
  daRota,
  abaInicial,
}: Props) {
  const [aba, setAba] = useAbaInicial(abaInicial ?? null);
  const Escanear = daRota.escanear;
  const aoIr = (acao: Acao) => {
    if (acao === "documentos") return rolarAte("documentos-da-pasta");
    setAba(acao === "producao" ? "Produção Jurídica" : "Processos");
    rolarAte("abas-da-pasta");
  };
  return (
    <div className="mx-auto max-w-4xl space-y-3">
      <TopoDaDemanda pasta={pasta} aoVoltar={aoVoltar} daRota={daRota} />
      <CabecalhoDaDemanda key={pasta.id} pasta={pasta} gestor={daRota.gestor} />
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
        <ListaDeAnexos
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
