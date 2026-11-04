import { useDeferredValue, useState, type ReactNode } from "react";

import { EstadoErro } from "@/ui/estado";
import { Input } from "@/ui/input";

import {
  textoDoMover,
  useMoverEtapa,
  useQuadro,
  type CartaoFunil,
  type ColunaFunil,
} from "../api/funil";
import { FaixaDeDistribuicao } from "./faixa-de-distribuicao";
import { Icone } from "./icones";
import { PainelDoContato } from "./painel/painel-do-contato";
import type { Ligacoes, Template } from "./painel/template";
import { QuadroDoFunil } from "./quadro-do-funil";

interface Props {
  aoVerConversa: (conversaId: string) => void;
  template: Template;
  ligacoes: Ligacoes;
}

type Mover = ReturnType<typeof useMoverEtapa>;

interface AvisoOk {
  tipo: "ok";
  texto: string;
  aoDesfazer: () => void;
}

interface AvisoErro {
  tipo: "erro";
  texto: string;
}

type Aviso = AvisoOk | AvisoErro;

export function TelaDoFunil({ aoVerConversa, template, ligacoes }: Props) {
  const [busca, setBusca] = useState("");
  const termo = useDeferredValue(busca.trim().slice(0, 100));
  const quadro = useQuadro(termo);
  const mover = useMoverEtapa();
  const [aviso, setAviso] = useState<Aviso | null>(null);
  const [aberto, setAberto] = useState<string | null>(null);
  if (quadro.isPending) return <CarregandoFunil />;
  if (quadro.isError || quadro.data === undefined) {
    return <Falha aoTentar={() => void quadro.refetch()} />;
  }
  return (
    <main className="flex h-full min-w-0 flex-col gap-4 overflow-auto p-4">
      <Cabecalho busca={busca} aoBuscar={setBusca} />
      <FaixaDeDistribuicao colunas={quadro.data.colunas} />
      <QuadroDoFunil
        colunas={quadro.data.colunas}
        aoMover={(cartao, para, rotulo) => gravar(mover, cartao, para, rotulo, setAviso)}
        aoVerConversa={aoVerConversa}
        aoAbrir={(cartao) => setAberto(cartao.contatoId)}
      />
      <Painel
        colunas={quadro.data.colunas}
        contatoId={aberto}
        template={template}
        ligacoes={ligacoes}
        aoFechar={() => setAberto(null)}
        aoMover={(cartao, para, rotulo) => {
          setAberto(null);
          gravar(mover, cartao, para, rotulo, setAviso);
        }}
      />
      {aviso !== null && (
        <AvisoDeMover aviso={aviso} pendente={mover.isPending} aoFechar={() => setAviso(null)} />
      )}
    </main>
  );
}

function gravar(
  mover: Mover,
  cartao: CartaoFunil,
  para: string,
  rotulo: string,
  setAviso: (aviso: Aviso | null) => void,
) {
  if (cartao.etapaId === para) return;
  mover.mutate(pedido(cartao.contatoId, cartao.etapaId, para), {
    onSuccess: (posicao) => setAviso(avisoDeOk(mover, cartao, posicao.etapaId, rotulo, setAviso)),
    onError: (erro) => setAviso({ tipo: "erro", texto: textoDoMover(erro) }),
  });
}

function pedido(contatoId: string, de: string, para: string) {
  return { contatoId, de, para, chave: crypto.randomUUID() };
}

function avisoDeOk(
  mover: Mover,
  cartao: CartaoFunil,
  etapaAtual: string,
  rotulo: string,
  setAviso: (aviso: Aviso | null) => void,
): AvisoOk {
  return {
    tipo: "ok",
    texto: `Movido para ${rotulo}`,
    aoDesfazer: () =>
      mover.mutate(pedido(cartao.contatoId, etapaAtual, cartao.etapaId), {
        onSuccess: () => setAviso(null),
        onError: (erro) => setAviso({ tipo: "erro", texto: textoDoMover(erro) }),
      }),
  };
}

function Cabecalho({ busca, aoBuscar }: { busca: string; aoBuscar: (valor: string) => void }) {
  return (
    <div className="flex flex-wrap items-center gap-3">
      <h1 className="text-lg font-semibold">Funil de Vendas</h1>
      <div className="relative w-full sm:w-64">
        <Icone
          nome="busca"
          className="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          name="busca"
          aria-label="Buscar contato"
          placeholder="Buscar contato..."
          value={busca}
          autoComplete="off"
          onChange={(evento) => aoBuscar(evento.target.value.slice(0, 100))}
          className="h-9 pl-9"
        />
      </div>
    </div>
  );
}

function CarregandoFunil() {
  return (
    <div role="status" aria-label="Carregando o funil" className="flex justify-center py-24">
      <span className="h-6 w-6 animate-spin rounded-full border-2 border-muted-foreground border-t-transparent" />
    </div>
  );
}

function Falha({ aoTentar }: { aoTentar: () => void }) {
  return (
    <EstadoErro mensagem="Não foi possível carregar o funil. Tente de novo." aoTentar={aoTentar} />
  );
}

function AvisoDeMover(p: { aviso: Aviso; pendente: boolean; aoFechar: () => void }) {
  const erro = p.aviso.tipo === "erro";
  return (
    <div
      role={erro ? "alert" : "status"}
      className="fixed bottom-4 left-1/2 z-20 flex -translate-x-1/2 items-center gap-3 rounded-lg border bg-card px-3 py-2 text-sm shadow-flutuante"
    >
      <span className={erro ? "text-destructive" : undefined}>{p.aviso.texto}</span>
      {p.aviso.tipo === "ok" && (
        <button
          type="button"
          disabled={p.pendente}
          onClick={p.aviso.aoDesfazer}
          className="font-medium text-canal-acento disabled:opacity-60"
        >
          Desfazer
        </button>
      )}
      <button type="button" onClick={p.aoFechar} className="text-muted-foreground">
        Fechar
      </button>
    </div>
  );
}

interface PropsDoPainel {
  colunas: ColunaFunil[];
  contatoId: string | null;
  template: Template;
  ligacoes: Ligacoes;
  aoFechar: () => void;
  aoMover: (cartao: CartaoFunil, para: string, rotulo: string) => void;
}

// mover pelo painel fecha o painel (spec 036, item 25)
function Painel(p: PropsDoPainel): ReactNode {
  const coluna = p.colunas.find((c) =>
    c.cartoes.some((cartao) => cartao.contatoId === p.contatoId),
  );
  const cartao = coluna?.cartoes.find((c) => c.contatoId === p.contatoId);
  if (coluna === undefined || cartao === undefined) return null;
  return (
    <PainelDoContato
      contato={{ ...cartao, etapaRotulo: coluna.etapa.rotulo }}
      template={p.template}
      ligacoes={p.ligacoes}
      aoFechar={p.aoFechar}
      aoMover={(para, rotulo) => p.aoMover(cartao, para, rotulo)}
    />
  );
}
