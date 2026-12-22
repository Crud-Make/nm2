import { useEffect, useRef, type ReactNode } from "react";

import { Label } from "@/ui/label";

import type { CatalogoDeCalculos, TipoDeCalculo } from "../../api/planilha";
import { chaveDoItem, itensDoGrupo } from "./blocos";
import { ItemDoFormulario } from "./campo-do-formulario";
import { PainelDoCalculo } from "./painel-do-calculo";
import { idDaSecao, idDoCampo, irPara, secoesDo, type Secao } from "./secoes";
import { SeletorDeProcesso } from "./seletor-de-processo";
import { LIMITE_DAS_OBSERVACOES, type Planilha } from "./use-planilha";
import { camposDo, visivel } from "./valores";
import { TITULO_DE_SECAO } from "./visual";

type Props = { p: Planilha; catalogo: CatalogoDeCalculos; tipo: TipoDeCalculo };

/*
 * O formulário sai do catálogo (spec 094, item 1; design.md §2): seções numeradas à esquerda,
 * separadas por divisor, e o painel com o tipo, as seções e o "Calcular" à direita.
 */
export function FormularioDoCalculo({ p, catalogo, tipo }: Props) {
  const secoes = secoesDo(tipo, p.valores, p.erros);
  const erro = p.calculo.error;
  const noCampo = erro?.campo !== undefined && campoNaTela(tipo, p, erro.campo);
  useFocoNoErro(p, noCampo);
  return (
    <div className="grid items-start gap-4 pb-32 lg:grid-cols-[minmax(0,1fr)_19rem] lg:pb-0">
      <div className="min-w-0 rounded-lg border bg-card">
        {secoes.map((s) => (
          <SecaoDoFormulario key={s.chave} secao={s}>
            <ConteudoDaSecao secao={s} p={p} />
          </SecaoDoFormulario>
        ))}
      </div>
      <PainelDoCalculo
        p={p}
        catalogo={catalogo}
        tipo={tipo}
        secoes={secoes}
        erroForaDoCampo={erro !== null && !noCampo}
      />
    </div>
  );
}

function SecaoDoFormulario({ secao: s, children }: { secao: Secao; children: ReactNode }) {
  const titulo = `${idDaSecao(s.chave)}-titulo`;
  return (
    <section
      id={idDaSecao(s.chave)}
      aria-labelledby={titulo}
      className="scroll-mt-4 space-y-4 border-t px-4 py-5 first:border-t-0 sm:px-6"
    >
      <h2 id={titulo} className="flex items-baseline gap-2.5">
        <span aria-hidden className="text-[13px] font-medium text-muted-foreground tabular-nums">
          {s.numero}
        </span>
        <span className={TITULO_DE_SECAO}>{s.titulo}</span>
      </h2>
      {children}
    </section>
  );
}

function ConteudoDaSecao({ secao, p }: { secao: Secao; p: Planilha }) {
  if (secao.chave === "vinculo") {
    return <SeletorDeProcesso vinculo={p.vinculo} aoEscolher={p.setVinculo} />;
  }
  if (secao.chave === "observacoes") return <Observacoes p={p} />;
  return (
    <div className="grid gap-x-4 gap-y-4 sm:grid-cols-2">
      {itensDoGrupo(secao.campos, p.valores).map((item) => (
        <ItemDoFormulario
          key={chaveDoItem(item)}
          item={item}
          valores={p.valores}
          erros={p.erros}
          aoMudar={p.mudar}
        />
      ))}
    </div>
  );
}

// a cada "Calcular" com erro (local ou 422 do servidor), o foco vai ao primeiro campo marcado
function useFocoNoErro(p: Planilha, noCampo: boolean) {
  const erros = useRef(p.erros);
  useEffect(() => {
    erros.current = p.erros;
  });
  const campoDoServidor = noCampo ? p.calculo.error?.campo : undefined;
  const { tentativa } = p;
  const erroDoServidor = p.calculo.error;
  useEffect(() => {
    if (tentativa === 0 && erroDoServidor === null) return;
    const chave = campoDoServidor ?? Object.keys(erros.current)[0];
    if (chave !== undefined) irPara(idDoCampo(chave));
  }, [tentativa, erroDoServidor, campoDoServidor]);
}

function Observacoes({ p }: { p: Planilha }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor="calculo-observacoes" className="sr-only">
        Observações
      </Label>
      <textarea
        id="calculo-observacoes"
        value={p.observacoes}
        onChange={(e) => p.setObservacoes(e.target.value)}
        maxLength={LIMITE_DAS_OBSERVACOES}
        rows={3}
        placeholder="Ex.: o título fixou INPC e juros de 1% ao mês"
        className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm placeholder:text-muted-foreground focus-visible:border-ring focus-visible:outline-none"
      />
      <p className="text-right text-[11px] text-muted-foreground tabular-nums">
        {p.observacoes.length} de {LIMITE_DAS_OBSERVACOES}
      </p>
    </div>
  );
}

// o erro só fica embaixo do campo se o campo está na tela; senão, vai para perto do botão
function campoNaTela(tipo: TipoDeCalculo, p: Planilha, campo: string): boolean {
  const chave = campo.split(/[[.]/)[0];
  return camposDo(tipo).some((c) => c.chave === chave && visivel(c, p.valores));
}
