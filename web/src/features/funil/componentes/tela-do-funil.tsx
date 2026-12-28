import { useDeferredValue, useState, type ReactNode } from "react";

import { AvisoDeFalha, EstadoErro } from "@/ui/estado";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import {
  textoDoErro,
  textoDoMover,
  useMoverEtapa,
  useQuadro,
  useReabrir,
  type CartaoFunil,
  type CartaoPerdido,
  type ColunaFunil,
} from "../api/funil";
import { textoDoErroDaTriagem, textoDoResultado, useClassificar } from "../api/triagem";
import { AvisoDeMover, type Aviso, type AvisoOk } from "./aviso";
import { EtapasDoFunil } from "./etapas-do-funil";
import { PlaybooksDoFunil } from "./playbooks-do-funil";
import { FaixaDeDistribuicao } from "./faixa-de-distribuicao";
import { Icone } from "./icones";
import { PainelDoContato } from "./painel/painel-do-contato";
import type { Ligacoes, Reunioes, Template } from "./painel/template";
import { PedidoDeMotivo } from "./pedido-de-motivo";
import { QuadroDoFunil } from "./quadro-do-funil";
import { TriagemDeContatos } from "./triagem-de-contatos";

interface Props {
  // ?contato=<id> (link do Bom dia, spec 093) abre o painel do contato
  contatoAberto?: string;
  aoVerConversa: (conversaId: string) => void;
  template: Template;
  ligacoes: Ligacoes;
  reunioes: Reunioes;
}

type Mover = ReturnType<typeof useMoverEtapa>;
type Reabrir = ReturnType<typeof useReabrir>;

export function TelaDoFunil({ aoVerConversa, template, ligacoes, reunioes, contatoAberto }: Props) {
  const [busca, setBusca] = useState("");
  const termo = useDeferredValue(busca.trim().slice(0, 100));
  const quadro = useQuadro(termo);
  const mover = useMoverEtapa();
  const classificar = useClassificar();
  const reabrir = useReabrir();
  const [aviso, setAviso] = useState<Aviso | null>(null);
  const [aberto, setAberto] = useState<string | null>(contatoAberto ?? null);
  const [perdendo, setPerdendo] = useState<CartaoFunil | null>(null);
  const [etapas, setEtapas] = useState(false);
  const [playbooks, setPlaybooks] = useState(false);
  if (quadro.isPending) return <CarregandoFunil />;
  if (quadro.data === undefined) {
    return <Falha aoTentar={() => void quadro.refetch()} />;
  }
  return (
    <main className="flex h-full min-w-0 flex-col gap-3 overflow-auto px-4 py-3">
      <AvisoDeFalha consulta={quadro} />
      <Topo
        busca={busca}
        aoBuscar={setBusca}
        aoVer={aoVerConversa}
        aoAvisar={setAviso}
        aoEtapas={() => setEtapas(true)}
        aoPlaybooks={() => setPlaybooks(true)}
      />
      {etapas && <EtapasDoFunil aoFechar={() => setEtapas(false)} />}
      {playbooks && <PlaybooksDoFunil aoFechar={() => setPlaybooks(false)} />}
      <FaixaDeDistribuicao colunas={quadro.data.colunas} />
      <QuadroDoFunil
        colunas={quadro.data.colunas}
        perdidos={quadro.data.perdidos}
        aoPerder={setPerdendo}
        aoReabrir={(cartao, para) => voltar(reabrir, cartao, quadro.data.colunas, setAviso, para)}
        aoMover={(cartao, para, rotulo) => gravar(mover, cartao, para, rotulo, setAviso)}
        aoVerConversa={aoVerConversa}
        aoAbrir={(cartao) => setAberto(cartao.contatoId)}
        aoNaoLead={(cartao) => tirar(classificar, cartao, setAviso)}
      />
      <Painel
        colunas={quadro.data.colunas}
        perdidos={quadro.data.perdidos}
        contatoId={aberto}
        template={template}
        ligacoes={ligacoes}
        reunioes={reunioes}
        aoFechar={() => setAberto(null)}
        aoMover={(cartao, para, rotulo) => {
          setAberto(null);
          if ("perdidoEm" in cartao) voltar(reabrir, cartao, quadro.data.colunas, setAviso, para);
          else gravar(mover, cartao, para, rotulo, setAviso);
        }}
      />
      {perdendo !== null && (
        <PedidoDeMotivo
          contatoId={perdendo.contatoId}
          nome={nomeDe(perdendo)}
          aoFechar={() => setPerdendo(null)}
          aoMarcar={(texto) => {
            setPerdendo(null);
            setAviso({ tipo: "ok", texto });
          }}
        />
      )}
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

function tirar(
  classificar: ReturnType<typeof useClassificar>,
  cartao: CartaoFunil,
  setAviso: (aviso: Aviso | null) => void,
) {
  const nome = nomeDe(cartao);
  classificar.mutate(
    { contatoId: cartao.contatoId, decisao: "nao_lead" },
    {
      onSuccess: (valeu) => setAviso(textoDoResultado(nome, "nao_lead", valeu)),
      onError: (erro) => setAviso({ tipo: "erro", texto: textoDoErroDaTriagem(erro) }),
    },
  );
}

// "para": arrastou da coluna Perdido para essa etapa (spec 061, item 11)
function voltar(
  reabrir: Reabrir,
  cartao: CartaoFunil,
  colunas: ColunaFunil[],
  setAviso: (aviso: Aviso | null) => void,
  para?: string,
) {
  reabrir.mutate(
    { contatoId: cartao.contatoId, para },
    {
      onSuccess: ({ etapaId }) => {
        const etapa = colunas.find((coluna) => coluna.etapa.id === etapaId)?.etapa.rotulo;
        setAviso({ tipo: "ok", texto: `${nomeDe(cartao)} voltou para ${etapa ?? "o funil"}` });
      },
      onError: (erro) => setAviso({ tipo: "erro", texto: textoDoErro("reabrir", erro) }),
    },
  );
}

function nomeDe(cartao: CartaoFunil) {
  return cartao.nome !== "" ? cartao.nome : cartao.telefone;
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

// a triagem fica acima do quadro (spec 036, item 15)
function Topo(p: {
  busca: string;
  aoBuscar: (valor: string) => void;
  aoVer: (conversaId: string) => void;
  aoAvisar: (aviso: Aviso) => void;
  aoEtapas: () => void;
  aoPlaybooks: () => void;
}) {
  return (
    <>
      <Cabecalho
        busca={p.busca}
        aoBuscar={p.aoBuscar}
        aoEtapas={p.aoEtapas}
        aoPlaybooks={p.aoPlaybooks}
      />
      <TriagemDeContatos aoVerConversa={p.aoVer} aoAvisar={p.aoAvisar} />
    </>
  );
}

function Cabecalho(p: {
  busca: string;
  aoBuscar: (valor: string) => void;
  aoEtapas: () => void;
  aoPlaybooks: () => void;
}) {
  const { busca, aoBuscar } = p;
  return (
    <div className="flex flex-wrap items-center gap-2">
      <h1 className="mr-1 text-xl font-semibold">Funil de Vendas</h1>
      <div className="relative w-full sm:w-64">
        <Icone
          nome="busca"
          className="pointer-events-none absolute top-1/2 left-2.5 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          name="busca"
          aria-label="Buscar contato"
          placeholder="Buscar contato..."
          value={busca}
          autoComplete="off"
          onChange={(evento) => aoBuscar(evento.target.value.slice(0, 100))}
          className="h-8 pl-8 text-[13px]"
        />
      </div>
      <Button variante="contorno" className="h-8 text-[13px]" onClick={p.aoEtapas}>
        Etapas
      </Button>
      <Button variante="contorno" className="h-8 text-[13px]" onClick={p.aoPlaybooks}>
        Playbooks
      </Button>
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

interface PropsDoPainel {
  colunas: ColunaFunil[];
  perdidos: CartaoPerdido[];
  contatoId: string | null;
  template: Template;
  ligacoes: Ligacoes;
  reunioes: Reunioes;
  aoFechar: () => void;
  aoMover: (cartao: CartaoFunil, para: string, rotulo: string) => void;
}

// mover pelo painel fecha o painel (spec 036, item 25)
// o perdido abre o mesmo painel; mover por ele reabre na etapa escolhida
function Painel(p: PropsDoPainel): ReactNode {
  const coluna = p.colunas.find((c) =>
    c.cartoes.some((cartao) => cartao.contatoId === p.contatoId),
  );
  const perdido = p.perdidos.find((c) => c.contatoId === p.contatoId);
  const cartao = coluna?.cartoes.find((c) => c.contatoId === p.contatoId) ?? perdido;
  if (cartao === undefined) return null;
  return (
    <PainelDoContato
      contato={{ ...cartao, etapaRotulo: coluna?.etapa.rotulo ?? "Perdido" }}
      template={p.template}
      ligacoes={p.ligacoes}
      reunioes={p.reunioes}
      aoFechar={p.aoFechar}
      aoMover={(para, rotulo) => p.aoMover(cartao, para, rotulo)}
    />
  );
}
