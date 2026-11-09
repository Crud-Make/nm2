import { Quadro, type ColunaDoQuadro, type Soltura } from "@/ui/quadro/quadro";

import type { CartaoFunil, ColunaFunil } from "../api/funil";
import { tomDaColuna } from "../regras";
import { CartaoDoLead } from "./cartao-do-lead";

interface Props {
  colunas: ColunaFunil[];
  aoMover: (cartao: CartaoFunil, etapaId: string, rotulo: string) => void;
  aoVerConversa: (conversaId: string) => void;
  aoAbrir: (cartao: CartaoFunil) => void;
  aoNaoLead: (cartao: CartaoFunil) => void;
}

interface ColunaDoFunil extends ColunaDoQuadro<CartaoFunil> {
  etapa: ColunaFunil["etapa"];
  total: number;
}

export function QuadroDoFunil(props: Props) {
  const { colunas } = props;
  if (colunas.length === 0) {
    return (
      <p className="py-8 text-center text-sm text-muted-foreground">
        Nenhuma etapa ligada no funil.
      </p>
    );
  }
  const soltar = (soltura: Soltura) => {
    const destino = destinoDoArraste(colunas, soltura.itemId, soltura.paraColunaId);
    if (destino) props.aoMover(destino.cartao, destino.para, destino.rotulo);
  };
  return (
    <Quadro
      colunas={colunas.map(colunaDoQuadro)}
      idDoItem={(cartao) => cartao.contatoId}
      renderCabecalho={(coluna, indice) => <Cabecalho coluna={coluna} indice={indice} />}
      renderCartao={(cartao, coluna) => <Cartao {...props} cartao={cartao} coluna={coluna} />}
      renderVazio={(alvo) => (
        <p className="py-6 text-center text-[11px] text-muted-foreground/60">
          {alvo ? "Solte aqui" : "Vazio"}
        </p>
      )}
      aoSoltar={soltar}
    />
  );
}

function colunaDoQuadro(coluna: ColunaFunil): ColunaDoFunil {
  const { etapa, cartoes, total } = coluna;
  return { id: etapa.id, rotulo: etapa.rotulo, itens: cartoes, etapa, total };
}

function Cartao(p: Props & { cartao: CartaoFunil; coluna: ColunaDoFunil }) {
  const { cartao } = p;
  return (
    <CartaoDoLead
      cartao={cartao}
      chave={p.coluna.etapa.chave}
      outras={outrasEtapas(p.colunas, p.coluna.id)}
      aoMover={(etapaId, rotulo) => p.aoMover(cartao, etapaId, rotulo)}
      aoVerConversa={verConversa(cartao, p.aoVerConversa)}
      aoAbrir={() => p.aoAbrir(cartao)}
      aoNaoLead={() => p.aoNaoLead(cartao)}
    />
  );
}

function Cabecalho({ coluna, indice }: { coluna: ColunaDoFunil; indice: number }) {
  const { etapa } = coluna;
  return (
    <header className="min-w-0">
      <div className="mb-2 h-1 rounded-full" style={{ backgroundColor: tomDaColuna(indice) }} />
      <div className="flex min-w-0 items-center gap-1.5 px-0.5">
        <span
          className="min-w-0 truncate text-[11px] font-medium"
          title={etapa.descricao || undefined}
        >
          {etapa.rotulo}
        </span>
        <span className="ml-auto shrink-0 text-[11px] text-muted-foreground tabular-nums">
          {coluna.total}
        </span>
      </div>
    </header>
  );
}

function verConversa(cartao: CartaoFunil, aoVer: (conversaId: string) => void) {
  const conversaId = cartao.conversaId;
  return conversaId === undefined ? undefined : () => aoVer(conversaId);
}

function outrasEtapas(colunas: ColunaFunil[], atual: string) {
  return colunas
    .filter((coluna) => coluna.etapa.id !== atual)
    .map((coluna) => ({ id: coluna.etapa.id, rotulo: coluna.etapa.rotulo }));
}

function destinoDoArraste(colunas: ColunaFunil[], contatoId: string, etapaId: string) {
  const cartao = acharCartao(colunas, contatoId);
  const destino = colunas.find((coluna) => coluna.etapa.id === etapaId);
  if (!cartao || !destino || cartao.etapaId === destino.etapa.id) return undefined;
  return { cartao, para: destino.etapa.id, rotulo: destino.etapa.rotulo };
}

function acharCartao(colunas: ColunaFunil[], contatoId: string) {
  for (const coluna of colunas) {
    const cartao = coluna.cartoes.find((item) => item.contatoId === contatoId);
    if (cartao) return cartao;
  }
  return undefined;
}
