import { cn } from "cn";

import { Button } from "@/ui/button";

import type { ErroDaPlanilha } from "../../api/erro-da-planilha";
import type { CatalogoDeCalculos, TipoDeCalculo } from "../../api/planilha";
import { textoDaFalta } from "../../formatacao";
import { EscolhaDoTipo } from "./escolha-do-tipo";
import { idDaSecao, irPara, type Secao } from "./secoes";
import type { Planilha } from "./use-planilha";
import { BOTAO_PRIMARIO, CHIP_ERRO } from "./visual";

type Props = {
  p: Planilha;
  catalogo: CatalogoDeCalculos;
  tipo: TipoDeCalculo;
  secoes: Secao[];
  erroForaDoCampo: boolean;
};

/*
 * Painel do formulário (design.md §2): no computador fica parado à direita com o tipo, o processo,
 * as seções e o "Calcular"; no celular o tipo vai para o topo e o "Calcular" para a barra do rodapé.
 */
export function PainelDoCalculo({ p, catalogo, tipo, secoes, erroForaDoCampo }: Props) {
  const faltam = secoes.reduce((n, s) => n + s.vazios.length, 0);
  return (
    <aside
      aria-label="Resumo do formulário"
      className="order-first space-y-4 rounded-lg border bg-card p-4 lg:sticky lg:top-4 lg:order-none lg:self-start"
    >
      <EscolhaDoTipo catalogo={catalogo} tipo={tipo} aoTrocar={p.trocarTipo} />
      <p className="text-xs">
        <span className="text-muted-foreground">Processo: </span>
        {p.vinculo === null ? (
          <span className="text-muted-foreground">nenhum escolhido</span>
        ) : (
          <span className="tabular-nums">{p.vinculo.rotulo}</span>
        )}
      </p>
      <ListaDasSecoes secoes={secoes} />
      <BarraDoCalcular p={p} faltam={faltam} erroForaDoCampo={erroForaDoCampo} />
    </aside>
  );
}

function situacao(s: Secao): { texto: string; erro: boolean } {
  if (s.comErro.length > 0) return { texto: "falta corrigir", erro: true };
  if (s.chave === "vinculo" || s.chave === "observacoes") return { texto: "opcional", erro: false };
  if (s.vazios.length === 0) return { texto: "completo", erro: false };
  return { texto: `faltam ${s.vazios.length}`, erro: false };
}

function ListaDasSecoes({ secoes }: { secoes: Secao[] }) {
  return (
    <nav aria-label="Seções do formulário" className="hidden border-t pt-3 lg:block">
      <ol className="list-decimal space-y-0.5 pl-5 text-[13px] marker:text-muted-foreground">
        {secoes.map((s) => {
          const { texto, erro } = situacao(s);
          const alvo = s.comErro[0] ?? s.vazios[0];
          // o título vai como texto solto no botão: o nome da seção na tela é só o do título dela
          return (
            <li key={s.chave} className="pl-1 marker:tabular-nums">
              <button
                type="button"
                onClick={() => irPara(alvo ?? idDaSecao(s.chave), s.chave)}
                className="flex w-full items-baseline justify-between gap-2 rounded-sm px-1.5 py-1 text-left hover:bg-pairar focus-visible:outline-2 focus-visible:outline-(--calc-acento)"
              >
                {s.titulo}
                <span
                  className={cn(
                    "shrink-0 text-[11px] tabular-nums",
                    erro ? CHIP_ERRO : "text-muted-foreground",
                  )}
                >
                  {texto}
                </span>
              </button>
            </li>
          );
        })}
      </ol>
    </nav>
  );
}

type PropsDaBarra = { p: Planilha; faltam: number; erroForaDoCampo: boolean };

// no celular, fixa no rodapé; no computador, o fim do painel
function BarraDoCalcular({ p, faltam, erroForaDoCampo }: PropsDaBarra) {
  return (
    <div className="fixed inset-x-0 bottom-0 z-20 space-y-2 border-t bg-card px-4 py-3 lg:static lg:z-auto lg:px-0 lg:pt-3 lg:pb-0">
      <Avisos p={p} erroForaDoCampo={erroForaDoCampo} />
      <div className="flex items-center gap-3 lg:flex-col lg:items-stretch">
        <p className="flex-1 text-xs text-muted-foreground tabular-nums lg:order-last lg:text-center">
          {faltam === 0
            ? "Obrigatórios preenchidos"
            : `${faltam} ${faltam === 1 ? "obrigatório falta" : "obrigatórios faltam"}`}
        </p>
        <Button
          onClick={p.calcular}
          disabled={p.calculo.isPending || !p.calculavel}
          className={cn("min-w-32 lg:w-full", BOTAO_PRIMARIO)}
        >
          {p.calculo.isPending ? "Calculando..." : "Calcular"}
        </Button>
      </div>
    </div>
  );
}

function Avisos({ p, erroForaDoCampo }: { p: Planilha; erroForaDoCampo: boolean }) {
  const erro = p.calculo.error;
  const temErroLocal = Object.keys(p.erros).length > 0 && erro === null;
  return (
    <>
      {erro !== null && erroForaDoCampo && (
        <div role="alert" className="space-y-1 text-xs text-destructive">
          {erro.faltando.length === 0 ? <p>{erro.message}</p> : <Faltas erro={erro} />}
        </div>
      )}
      {temErroLocal && (
        <p role="alert" className="text-xs text-destructive">
          Confira os campos marcados.
        </p>
      )}
      {!p.calculavel && (
        <p className="text-xs text-muted-foreground">
          Este tipo ainda não calcula pela tela; escolha outro no tipo de cálculo.
        </p>
      )}
      {p.refazId !== null && (
        <p className="text-xs text-muted-foreground">
          Refazendo um cálculo gravado, com as regras de hoje.
        </p>
      )}
    </>
  );
}

function Faltas({ erro }: { erro: ErroDaPlanilha }) {
  return erro.faltando.map((f) => <p key={f.serie}>{textoDaFalta(f)}</p>);
}
