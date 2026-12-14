import type { ReactNode } from "react";

import { Button } from "@/ui/button";
import { Esqueleto } from "@/ui/estado";

import { useProcessosDaPasta } from "../api/abas-ligadas";
import type { Pasta } from "../api/pasta";
import { CabecalhoDaDemanda } from "./cabecalho-da-demanda";
import { CampoQueGrava } from "./campo-que-grava";
import { dataCurta } from "./formatos";
import { Icone } from "./icones";
import { ListaDeAnexos } from "./lista-de-anexos";
import { SeletorDeResponsavel } from "./seletores-da-pasta";

interface Props {
  pasta: Pasta;
  aoVoltar: () => void;
  aoVerDetalhes: () => void;
}

// a demanda à esquerda da pasta (NM ONE DemandaDoCliente.tsx), gravando ao sair do campo (spec 067, item 10)
export function DemandaDoCliente({ pasta, aoVoltar, aoVerDetalhes }: Props) {
  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between gap-2">
        <Button variante="fantasma" className="-ml-2 h-8 gap-1.5" onClick={aoVoltar}>
          <Icone nome="anterior" /> Voltar para a lista de clientes
        </Button>
        <Button variante="contorno" className="h-8" onClick={aoVerDetalhes}>
          Mais detalhes
        </Button>
      </div>
      <CabecalhoDaDemanda key={pasta.id} pasta={pasta} />
      <CampoQueGrava pasta={pasta} campo="descricao" rotulo="Adicionar descrição (opcional)" />
      <div className="grid gap-3 text-sm sm:grid-cols-3">
        <SeletorDeResponsavel pasta={pasta} campo="advogadoId" rotulo="Responsável" />
        <Dado rotulo="Data de cadastro">{dataCurta(pasta.criadoEm)}</Dado>
        <Dado rotulo="Última movimentação">{dataCurta(pasta.atualizadoEm)}</Dado>
      </div>
      <InformacoesDoCliente pasta={pasta} />
      <ListaDeAnexos pastaId={pasta.id} />
    </div>
  );
}

function Dado({ rotulo, children }: { rotulo: string; children: ReactNode }) {
  return (
    <div className="space-y-1">
      <p className="text-xs text-muted-foreground">{rotulo}</p>
      <div className="flex h-9 items-center text-sm tabular-nums">{children}</div>
    </div>
  );
}

// "Informações do cliente" (DemandaDoCliente.tsx:100-138): processo e sistema vêm do 1º processo
function InformacoesDoCliente({ pasta }: { pasta: Pasta }) {
  const processos = useProcessosDaPasta(pasta.id);
  const primeiro = processos.data?.[0];
  return (
    <section aria-labelledby="titulo-informacoes" className="space-y-3">
      <h2 id="titulo-informacoes" className="text-sm font-semibold">
        Informações do cliente
      </h2>
      <div className="grid gap-3 sm:grid-cols-2">
        <CampoQueGrava pasta={pasta} campo="rg" rotulo="RG" />
        <CampoQueGrava pasta={pasta} campo="cpfCnpj" rotulo="CPF" />
        <Dado rotulo="Número do processo">
          {processos.isPending ? (
            <Esqueleto className="h-4 w-40" />
          ) : processos.isError ? (
            <span className="text-xs text-destructive">Não foi possível ler os processos</span>
          ) : (
            (primeiro?.numeroCnj ?? "—")
          )}
        </Dado>
        <Dado rotulo="Sistema">{processos.isPending ? "" : (primeiro?.tribunal ?? "—")}</Dado>
        <CampoQueGrava pasta={pasta} campo="endereco" rotulo="Endereço" />
        <CampoQueGrava pasta={pasta} campo="cep" rotulo="CEP" />
        <CampoQueGrava
          pasta={pasta}
          campo="titulo"
          rotulo="Tipo de demanda"
          classe="sm:col-span-2"
        />
      </div>
    </section>
  );
}
