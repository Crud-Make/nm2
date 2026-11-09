import { useState, type FormEvent, type ReactNode } from "react";

import { Botoes, Progresso } from "./paginacao";
import { Perguntas } from "./perguntas";
import {
  paginaDe,
  paginasVisiveis,
  primeiraFaltando,
  type PerguntaDaPagina,
  type Respostas,
  type Valor,
} from "./respostas";

const FALTA = "Responda esta pergunta.";

type ErroDaPergunta = { perguntaId: string; texto: string };

interface Props {
  nome: string;
  descricao?: string;
  perguntas: readonly PerguntaDaPagina[];
  textoBotao: string;
  enviando?: boolean;
  // o erro que o servidor mandou para uma pergunta (422 com o id)
  erro?: ErroDaPergunta;
  // a cor do tema no botão e na barra de progresso
  corPrimaria?: string;
  // o que vai acima do título, só na primeira página (capa)
  topo?: ReactNode;
  // o que vai entre as perguntas e o botão (isca, captcha, erro geral)
  extra?: ReactNode;
  aoEnviar: (respostas: Respostas) => void;
}

// o formulário preenchível, uma página por vez: confere as obrigatórias da página antes de seguir
export function FolhaDoFormulario(p: Props) {
  const [respostas, setRespostas] = useState<Respostas>({});
  const [faltando, setFaltando] = useState<string>();
  const paginas = paginasVisiveis(p.perguntas, respostas);
  const [atual, setIndice] = usePagina(p.perguntas, paginas, p.erro);
  const ultima = atual === paginas.length - 1;
  const avancar = (e: FormEvent) => {
    e.preventDefault();
    const daPagina = p.perguntas.filter((x) => paginaDe(x) === paginas[atual]);
    const falta = primeiraFaltando(daPagina, respostas);
    setFaltando(falta);
    if (falta !== undefined) return document.getElementById(falta)?.focus();
    if (ultima) return p.aoEnviar(respostas);
    setIndice(atual + 1);
  };
  return (
    <form noValidate onSubmit={avancar} className="flex flex-col gap-6">
      {atual === 0 && p.topo}
      <Cabecalho nome={p.nome} descricao={p.descricao} />
      <Progresso atual={atual} total={paginas.length} cor={p.corPrimaria} />
      <TodasAsPaginas
        perguntas={p.perguntas}
        paginas={paginas}
        atual={atual}
        respostas={respostas}
        erro={faltando === undefined ? p.erro : { perguntaId: faltando, texto: FALTA }}
        aoMudar={(id, valor) => setRespostas((r) => ({ ...r, [id]: valor }))}
      />
      {ultima && p.extra}
      <Botoes
        primeira={atual === 0}
        ultima={ultima}
        textoBotao={p.textoBotao}
        enviando={p.enviando === true}
        cor={p.corPrimaria}
        aoVoltar={() => setIndice(atual - 1)}
      />
    </form>
  );
}

interface PaginasProps {
  perguntas: readonly PerguntaDaPagina[];
  paginas: readonly number[];
  atual: number;
  respostas: Respostas;
  erro: ErroDaPergunta | undefined;
  aoMudar: (perguntaId: string, valor: Valor) => void;
}

// todas as páginas ficam montadas, só a atual aparece: voltar não perde o arquivo nem a assinatura
function TodasAsPaginas({ perguntas, paginas, atual, ...resto }: PaginasProps) {
  return paginas.map((pagina, i) => (
    <div key={pagina} hidden={i !== atual}>
      <Perguntas perguntas={perguntas.filter((x) => paginaDe(x) === pagina)} {...resto} />
    </div>
  ));
}

// a página aberta; o 422 do servidor (objeto novo a cada erro) leva para a página da pergunta
function usePagina(
  perguntas: readonly PerguntaDaPagina[],
  paginas: readonly number[],
  erro: ErroDaPergunta | undefined,
) {
  const [indice, setIndice] = useState(0);
  const [erroVisto, setErroVisto] = useState(erro);
  if (erro !== erroVisto) {
    setErroVisto(erro);
    const alvo = perguntas.find((x) => x.id === erro?.perguntaId);
    const pagina = alvo === undefined ? -1 : paginas.indexOf(paginaDe(alvo));
    if (pagina >= 0) setIndice(pagina);
  }
  return [Math.min(indice, paginas.length - 1), setIndice] as const;
}

function Cabecalho({ nome, descricao }: { nome: string; descricao: string | undefined }) {
  return (
    <header className="flex flex-col gap-2">
      <h1 className="text-xl font-semibold">{nome}</h1>
      {descricao !== undefined && descricao !== "" && (
        <p className="text-sm whitespace-pre-line text-muted-foreground">{descricao}</p>
      )}
    </header>
  );
}
