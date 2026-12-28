import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";

import { tipoCalculavel, type TipoDeCalculo } from "../../api/planilha";
import { dataBr, textoDaFalta } from "../../formatacao";
import { LerDocumentoDoInss } from "../ler-documento-inss";
import { NOME_DA_AREA } from "./areas";
import type { PropsDaColunaParametros } from "./colunas";
import { FormularioDoCalculo, useFocoNoErro } from "./formulario-do-calculo";
import { IconeParametro } from "./icones-dos-parametros";
import { useRascunhoDoNavegador } from "./rascunho";
import { BOTAO_PRIMARIO, CABECALHO_DA_COLUNA, CHIP_ATENCAO, TITULO_DA_COLUNA } from "./visual";

/*
 * Coluna 2 da tela de Cálculos (design.md §6): "Parâmetros do cálculo — <área>", o tipo quando a
 * área tem mais de um, os grupos em blocos recolhíveis e o rodapé fixo com "Salvar rascunho" e
 * "Calcular". O cartão em volta é da casca; aqui vêm o cabeçalho, o miolo que rola e o rodapé.
 */
export function ColunaParametros(p: PropsDaColunaParametros) {
  const [fechados, setFechados] = useState<ReadonlySet<string>>(new Set());
  const abrir = (g: string) => setFechados((f) => new Set([...f].filter((x) => x !== g)));
  const alternar = (g: string) =>
    setFechados((f) => (f.has(g) ? new Set([...f].filter((x) => x !== g)) : new Set([...f, g])));
  useFocoNoErro({ ...p, abrir });
  return (
    <>
      <CabecalhoDosParametros {...p} />
      {/* relative: o texto só para leitor de tela (sr-only) fica preso aqui, não estica a página */}
      <div className="relative min-h-0 flex-1 space-y-3 overflow-y-auto px-4 pb-4">
        {p.tipo.tipo === "previdenciario_atrasados" && (
          <LerDocumentoDoInss aoConfirmar={(lidos) => p.aoRestaurar({ ...p.valores, ...lidos })} />
        )}
        {p.grupos.length === 0 ? (
          <p className="pt-2 text-sm text-muted-foreground">
            Este tipo não pede outros parâmetros; confira o contexto do caso e calcule.
          </p>
        ) : (
          <FormularioDoCalculo {...p} fechados={fechados} aoAlternar={alternar} />
        )}
      </div>
      <RodapeDosParametros {...p} />
    </>
  );
}

function CabecalhoDosParametros(p: PropsDaColunaParametros) {
  const { tipo } = p;
  return (
    <div className="shrink-0 space-y-2.5 px-4 pb-3">
      <div className={cn(CABECALHO_DA_COLUNA, "px-0 pb-0")}>
        <h2 className={TITULO_DA_COLUNA}>Parâmetros do cálculo — {NOME_DA_AREA[tipo.area]}</h2>
        {tipo.situacao === "em_conferencia" && <span className={CHIP_ATENCAO}>em conferência</span>}
      </div>
      {p.tiposDaArea.length > 1 && <SeletorDoTipo {...p} />}
      <p className="text-[11px] text-muted-foreground tabular-nums">
        {p.tiposDaArea.length > 1 ? "" : `${tipo.nome} · `}regras de {dataBr(tipo.versaoRegras)}
        {tipo.situacao === "em_conferencia" &&
          " · ainda sem gabarito oficial; confira o valor antes de juntar"}
      </p>
    </div>
  );
}

// o que o tipo ainda não faz vai escrito na própria opção, desabilitada
function rotuloDaOpcao(t: TipoDeCalculo): string {
  if (tipoCalculavel(t.tipo) === null) return `${t.nome} — ainda não calcula pela tela`;
  return t.nome;
}

function SeletorDoTipo({ tipo, tiposDaArea, aoTrocarTipo }: PropsDaColunaParametros) {
  return (
    <div className="space-y-1.5">
      <label htmlFor="calculo-tipo" className="text-xs font-medium text-muted-foreground">
        Tipo de cálculo
      </label>
      <select
        id="calculo-tipo"
        value={tipo.tipo}
        onChange={(e) => aoTrocarTipo(e.target.value)}
        className="h-8 w-full rounded-lg border border-input bg-card px-3 text-sm font-medium focus-visible:border-(--calc-acento) focus-visible:outline-none"
      >
        {tiposDaArea.map((t) => (
          <option key={t.tipo} value={t.tipo} disabled={tipoCalculavel(t.tipo) === null}>
            {rotuloDaOpcao(t)}
          </option>
        ))}
      </select>
    </div>
  );
}

function RodapeDosParametros(p: PropsDaColunaParametros) {
  const rascunho = useRascunhoDoNavegador(p.tipo.tipo, p.valores, p.aoRestaurar, p.refazendo);
  return (
    <div className="shrink-0 space-y-2 border-t bg-card px-4 py-3">
      <Avisos {...p} />
      <div className="flex items-center gap-2">
        <p role="status" className="min-w-0 flex-1 truncate text-xs text-muted-foreground">
          {rascunho.salvoEm !== null && `Rascunho salvo ${rascunho.salvoEm}`}
          {rascunho.falhou && "Este navegador não deixou guardar o rascunho."}
        </p>
        <Button variante="contorno" onClick={rascunho.salvar}>
          <IconeParametro nome="salvar" />
          Salvar rascunho
        </Button>
        <Button
          onClick={p.aoCalcular}
          disabled={p.calculando || !p.calculavel}
          className={cn("min-w-32", BOTAO_PRIMARIO)}
        >
          <IconeParametro nome="calcular" />
          {p.calculando ? "Calculando..." : "Calcular"}
        </Button>
      </div>
    </div>
  );
}

function Avisos({ erroDoServidor: erro, erros, calculavel, refazendo }: PropsDaColunaParametros) {
  const foraDoCampo = erro !== null && erro.campo === undefined;
  const temErroLocal = Object.keys(erros).length > 0 && erro === null;
  return (
    <>
      {foraDoCampo && (
        <div role="alert" className="space-y-1 text-xs text-destructive">
          {erro.faltando.length === 0 ? (
            <p>{erro.message}</p>
          ) : (
            erro.faltando.map((f) => <p key={f.serie}>{textoDaFalta(f)}</p>)
          )}
        </div>
      )}
      {temErroLocal && (
        <p role="alert" className="text-xs text-destructive">
          Confira os campos marcados.
        </p>
      )}
      {!calculavel && (
        <p className="text-xs text-muted-foreground">
          Este tipo ainda não calcula pela tela; escolha outro tipo de cálculo.
        </p>
      )}
      {refazendo && (
        <p className="text-xs text-muted-foreground">
          Refazendo um cálculo gravado, com as regras de hoje.
        </p>
      )}
    </>
  );
}
