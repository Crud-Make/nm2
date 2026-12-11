import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useAprovarRoteiro,
  useRecarregarRoteiro,
  useRoteiro,
  useSalvarRoteiro,
  type ItemDoRoteiro,
  type Roteiro,
} from "../api/roteiro";
import { ListaDoRoteiro } from "./lista-do-roteiro";

const MUDOU = "O roteiro mudou, recarregamos. Confira e salve de novo.";

// 409 (outra aba editou ou aprovou): avisa e relê roteiro e minuta
function useAvisoDeMudanca(minutaId: string) {
  const recarregar = useRecarregarRoteiro(minutaId);
  const [aviso, setAviso] = useState<string | null>(null);
  const aoMudarVersao = () => {
    setAviso(MUDOU);
    void recarregar();
  };
  return { aviso, aoMudarVersao };
}

// geração Planejada: a pessoa ajusta o roteiro e aprova; aprovado, a geração segue (spec 056, item 9)
export function TelaDoRoteiro({ minutaId }: { minutaId: string }) {
  const consulta = useRoteiro(minutaId);
  const { aviso, aoMudarVersao } = useAvisoDeMudanca(minutaId);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo o roteiro">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    if (ehStatus(consulta.error, 404))
      return <EstadoVazio titulo="O roteiro ainda não ficou pronto" />;
    return (
      <EstadoErro
        mensagem="Não foi possível ler o roteiro."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  return (
    <section aria-labelledby="titulo-roteiro" className="space-y-3">
      <Cabecalho />
      {aviso !== null && (
        <p role="alert" className="text-sm font-medium">
          {aviso}
        </p>
      )}
      <EdicaoDoRoteiro
        key={consulta.data.versao}
        minutaId={minutaId}
        roteiro={consulta.data}
        aoMudarVersao={aoMudarVersao}
      />
    </section>
  );
}

function Cabecalho() {
  return (
    <>
      <h3 id="titulo-roteiro" className="text-base font-semibold">
        Roteiro da minuta
      </h3>
      <p className="text-sm text-muted-foreground">
        Ajuste, corte ou reordene os itens. A minuta só é escrita depois que
        você aprovar.
      </p>
    </>
  );
}

interface PropsDaEdicao {
  minutaId: string;
  roteiro: Roteiro;
  aoMudarVersao: () => void;
}

function useEdicao({ minutaId, roteiro, aoMudarVersao }: PropsDaEdicao) {
  const [itens, setItens] = useState<ItemDoRoteiro[]>(roteiro.itens);
  const [alterado, setAlterado] = useState(false);
  const salvar = useSalvarRoteiro(minutaId);
  const aprovar = useAprovarRoteiro(minutaId);
  const mudar = (novos: ItemDoRoteiro[]) => {
    setItens(novos);
    setAlterado(true);
  };
  const seMudou = (erro: Error) => {
    if (ehStatus(erro, 409)) aoMudarVersao();
  };
  const gravar = () =>
    salvar
      .mutateAsync({ versao: roteiro.versao, itens })
      .catch((erro: Error) => {
        seMudou(erro);
        return null;
      });
  // com edição pendente, salva antes e aprova a versão nova
  const aprovarERedigir = async () => {
    const versao = alterado ? (await gravar())?.versao : roteiro.versao;
    if (versao !== undefined) aprovar.mutate(versao, { onError: seMudou });
  };
  return { itens, mudar, alterado, salvar, aprovar, gravar, aprovarERedigir };
}

function EdicaoDoRoteiro(props: PropsDaEdicao) {
  const e = useEdicao(props);
  const ocupado = e.salvar.isPending || e.aprovar.isPending;
  const valido =
    e.itens.length > 0 && e.itens.every((i) => i.titulo.trim() !== "");
  const erro = [e.salvar.error, e.aprovar.error].find(
    (x) => x !== null && !ehStatus(x, 409),
  );
  return (
    <div className="space-y-3">
      <ListaDoRoteiro itens={e.itens} aoMudar={e.mudar} />
      {erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível gravar o roteiro. Tente de novo em instantes.
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <Button
          variante="contorno"
          disabled={ocupado || !e.alterado || !valido}
          onClick={() => void e.gravar()}
        >
          {e.salvar.isPending ? "Salvando…" : "Salvar roteiro"}
        </Button>
        <Button
          disabled={ocupado || !valido}
          onClick={() => void e.aprovarERedigir()}
        >
          {e.aprovar.isPending ? "Aprovando…" : "Aprovar e escrever"}
        </Button>
      </div>
    </div>
  );
}
