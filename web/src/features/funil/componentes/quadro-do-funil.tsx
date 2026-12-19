import { Quadro, type ColunaDoQuadro, type Soltura } from "@/ui/quadro/quadro";

import {
  useRotuloDoMotivo,
  type CartaoFunil,
  type CartaoPerdido,
  type ColunaFunil,
} from "../api/funil";
import { tomDaColuna } from "../regras";
import { CartaoDoLead } from "./cartao-do-lead";

interface Props {
  colunas: ColunaFunil[];
  perdidos: CartaoPerdido[];
  aoMover: (cartao: CartaoFunil, etapaId: string, rotulo: string) => void;
  aoVerConversa: (conversaId: string) => void;
  aoAbrir: (cartao: CartaoFunil) => void;
  aoNaoLead: (cartao: CartaoFunil) => void;
  aoPerder: (cartao: CartaoFunil) => void;
  aoReabrir: (cartao: CartaoFunil, para?: string) => void;
}

interface ColunaDoFunil extends ColunaDoQuadro<CartaoFunil> {
  chave: string;
  descricao: string;
  total: number;
}

// a coluna Perdido não é etapa: id fora do formato uuid das etapas
const PERDIDO = "perdido";

const ehPerdido = (cartao: CartaoFunil): cartao is CartaoPerdido => "perdidoEm" in cartao;

export function QuadroDoFunil(props: Props) {
  const { colunas, perdidos } = props;
  if (colunas.length === 0) {
    return (
      <p className="py-8 text-center text-sm text-muted-foreground">
        Nenhuma etapa ligada no funil.
      </p>
    );
  }
  const soltar = ({ itemId, deColunaId, paraColunaId }: Soltura) => {
    const cartao = acharCartao(colunas, perdidos, itemId);
    if (!cartao || deColunaId === paraColunaId) return;
    if (paraColunaId === PERDIDO) return props.aoPerder(cartao);
    if (deColunaId === PERDIDO) return props.aoReabrir(cartao, paraColunaId);
    const destino = colunas.find((coluna) => coluna.etapa.id === paraColunaId);
    if (destino) props.aoMover(cartao, destino.etapa.id, destino.etapa.rotulo);
  };
  return (
    <Quadro
      colunas={[...colunas.map(colunaDoQuadro), colunaPerdido(perdidos)]}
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
  const { id, rotulo, chave, descricao } = etapa;
  return { id, rotulo, chave, descricao, itens: cartoes, total };
}

function colunaPerdido(perdidos: CartaoPerdido[]): ColunaDoFunil {
  const descricao = "Perdidos nos últimos 30 dias";
  return {
    id: PERDIDO,
    rotulo: "Perdido",
    chave: PERDIDO,
    descricao,
    itens: perdidos,
    total: perdidos.length,
  };
}

function Cartao(p: Props & { cartao: CartaoFunil; coluna: ColunaDoFunil }) {
  const { cartao } = p;
  const perdido = ehPerdido(cartao);
  const rotuloDoMotivoDaLista = useRotuloDoMotivo();
  return (
    <CartaoDoLead
      cartao={cartao}
      chave={p.coluna.chave}
      outras={perdido ? [] : outrasEtapas(p.colunas, p.coluna.id)}
      aoMover={(etapaId, rotulo) => p.aoMover(cartao, etapaId, rotulo)}
      aoVerConversa={verConversa(cartao, p.aoVerConversa)}
      aoAbrir={() => p.aoAbrir(cartao)}
      aoNaoLead={() => p.aoNaoLead(cartao)}
      perda={
        perdido
          ? { motivo: rotuloDoMotivo(cartao, rotuloDoMotivoDaLista), desde: cartao.perdidoEm }
          : undefined
      }
      aoPerder={perdido ? undefined : () => p.aoPerder(cartao)}
      aoReabrir={perdido ? () => p.aoReabrir(cartao) : undefined}
    />
  );
}

function rotuloDoMotivo(
  { motivo, motivoTexto }: CartaoPerdido,
  rotulo: (chave: CartaoPerdido["motivo"]) => string,
): string {
  return motivo === "outro" && motivoTexto ? `Outro: ${motivoTexto}` : rotulo(motivo);
}

// a coluna Perdido fica neutra: não é passo do funil
function Cabecalho({ coluna, indice }: { coluna: ColunaDoFunil; indice: number }) {
  const tom = coluna.id === PERDIDO ? "var(--muted-foreground)" : tomDaColuna(indice);
  return (
    <header className="min-w-0">
      <div className="mb-2 h-1 rounded-full" style={{ backgroundColor: tom }} />
      <div className="flex min-w-0 items-center gap-1.5 px-0.5">
        <span
          className="min-w-0 truncate text-[11px] font-medium"
          title={coluna.descricao || undefined}
        >
          {coluna.rotulo}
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

function acharCartao(colunas: ColunaFunil[], perdidos: CartaoPerdido[], contatoId: string) {
  const todos = [...colunas.flatMap((coluna) => coluna.cartoes), ...perdidos];
  return todos.find((cartao) => cartao.contatoId === contatoId);
}
