import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useReverter, useVersoes, type Papel, type VersaoAgente } from "../api/agentes";
import { formatarDataHora, mensagemDoErro } from "../formatacao";

const STATUS: Record<VersaoAgente["status"], string> = {
  rascunho: "Rascunho",
  publicada: "Atende agora",
  superada: "Substituída",
};

export function HistoricoDoPapel({ papel, admin }: { papel: Papel; admin: boolean }) {
  const [aberto, setAberto] = useState(false);
  return (
    <section className="space-y-2">
      <Button
        variante="fantasma"
        className="-ml-2 h-8 px-2"
        aria-expanded={aberto}
        onClick={() => setAberto(!aberto)}
      >
        {aberto ? "Fechar histórico" : "Ver histórico de versões"}
      </Button>
      {aberto && <ListaDeVersoes papel={papel} admin={admin} />}
    </section>
  );
}

function ListaDeVersoes({ papel, admin }: { papel: Papel; admin: boolean }) {
  const consulta = useVersoes(papel, true);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo o histórico">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler o histórico de versões."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) {
    return <p className="text-sm text-muted-foreground">Nenhuma versão gravada ainda.</p>;
  }
  return (
    <ol aria-label="Versões" className="divide-y border-y text-sm">
      {consulta.data.map((versao) => (
        <LinhaDaVersao key={versao.numero} papel={papel} versao={versao} admin={admin} />
      ))}
    </ol>
  );
}

function autoria(versao: VersaoAgente): string {
  if (versao.publicadaEm !== undefined) {
    const quem = versao.publicadaPor === undefined ? "pelo sistema" : `por ${versao.publicadaPor}`;
    return `Publicada em ${formatarDataHora(versao.publicadaEm)} ${quem}`;
  }
  const quem = versao.criadaPor === undefined ? "pelo sistema" : `por ${versao.criadaPor}`;
  return `Criada em ${formatarDataHora(versao.criadaEm)} ${quem}`;
}

interface PropsDaLinha {
  papel: Papel;
  versao: VersaoAgente;
  admin: boolean;
}

function LinhaDaVersao({ papel, versao, admin }: PropsDaLinha) {
  const [vendo, setVendo] = useState(false);
  return (
    <li className="space-y-2 py-3">
      <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <span className="font-medium tabular-nums">Versão {versao.numero}</span>
        <span className="text-xs text-muted-foreground">{STATUS[versao.status]}</span>
        <span className="flex-1 text-xs text-muted-foreground tabular-nums">{autoria(versao)}</span>
        <Button variante="fantasma" className="h-7 px-2" onClick={() => setVendo(!vendo)}>
          {vendo ? "Esconder texto" : `Ver texto da versão ${versao.numero}`}
        </Button>
      </div>
      {vendo && <TextoDaVersao versao={versao} />}
      {admin && versao.status === "superada" && <Reverter papel={papel} numero={versao.numero} />}
    </li>
  );
}

function TextoDaVersao({ versao }: { versao: VersaoAgente }) {
  return (
    <div className="space-y-2 rounded-lg bg-muted p-3">
      <p className="max-h-72 overflow-y-auto text-sm whitespace-pre-wrap">{versao.instrucoes}</p>
      {versao.palavras.length > 0 && (
        <p className="text-xs text-muted-foreground">
          Palavras do escritório: {versao.palavras.join(", ")}
        </p>
      )}
    </div>
  );
}

function Reverter({ papel, numero }: { papel: Papel; numero: number }) {
  const [confirmando, setConfirmando] = useState(false);
  const reverter = useReverter(papel);
  if (!confirmando) {
    return (
      <Button variante="contorno" className="h-8" onClick={() => setConfirmando(true)}>
        Voltar para a versão {numero}
      </Button>
    );
  }
  return (
    <div role="group" aria-label={`Confirmar volta à versão ${numero}`} className="space-y-2">
      <p className="text-sm">
        O rascunho atual, se houver, será descartado e a versão {numero} volta a atender na hora,
        como uma versão nova.
      </p>
      <div className="flex flex-wrap gap-2">
        <Button
          className="h-8"
          disabled={reverter.isPending}
          onClick={() => reverter.mutate(numero, { onSuccess: () => setConfirmando(false) })}
        >
          {reverter.isPending ? "Voltando…" : `Confirmar volta à versão ${numero}`}
        </Button>
        <Button variante="fantasma" className="h-8" onClick={() => setConfirmando(false)}>
          Cancelar
        </Button>
      </div>
      {reverter.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDoErro(
            reverter.error,
            "Não foi possível voltar para essa versão. Tente de novo.",
          )}
        </p>
      )}
    </div>
  );
}
