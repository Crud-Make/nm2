import { cn } from "cn";
import type { ReactNode } from "react";

import { Label } from "@/ui/label";

import type { CampoDoCalculo, CatalogoDeCalculos } from "../../api/planilha";
import { mesNumerico } from "../../formatacao";
import { NOME_DA_AREA } from "./areas";
import { chaveDoItem, itensDoGrupo, type ItemDoGrupo } from "./blocos";
import { ItemDoFormulario } from "./campo-do-formulario";
import type { GruposSeparados } from "./colunas";
import { Icone, type NomeDoIcone } from "./icones";
import { SeletorDeProcesso } from "./seletor-de-processo";
import { LIMITE_DAS_OBSERVACOES, type Planilha } from "./use-planilha";
import { BLOCO_DA_COLUNA, CABECALHO_DA_COLUNA, TITULO_DA_COLUNA } from "./visual";

type Props = {
  p: Planilha;
  catalogo: CatalogoDeCalculos;
  grupos: Pick<GruposSeparados, "identificacao" | "configuracoes">;
};

/*
 * Coluna 1 — Contexto do caso (design.md §6): o processo e o cliente, a identificação do processo,
 * as configurações do cálculo (índice, juros, datas-base) e as observações para o Caco.
 */
export function ColunaContexto({ p, catalogo, grupos }: Props) {
  const area = p.tipo === undefined ? undefined : NOME_DA_AREA[p.tipo.area];
  return (
    <section aria-labelledby="coluna-contexto" className="flex h-full min-h-0 flex-col">
      <div className={CABECALHO_DA_COLUNA}>
        <h2 id="coluna-contexto" className={TITULO_DA_COLUNA}>
          Contexto do caso
        </h2>
      </div>
      <div className="min-h-0 flex-1 space-y-3 overflow-y-auto px-5 pb-5">
        <IndicesDesatualizados catalogo={catalogo} />
        <Bloco icone="familia" titulo="Vincular cliente / processo">
          <SeletorDeProcesso vinculo={p.vinculo} aoEscolher={p.setVinculo} area={area} />
        </Bloco>
        {grupos.identificacao !== null && (
          <Bloco icone="documento" titulo="Dados do processo">
            <Campos campos={grupos.identificacao.campos} p={p} />
          </Bloco>
        )}
        {grupos.configuracoes.length > 0 && (
          <Bloco icone="ajustes" titulo="Configurações do cálculo">
            <Campos campos={grupos.configuracoes} p={p} />
          </Bloco>
        )}
        <Bloco icone="nota" titulo="Observações para o Caco">
          <Observacoes p={p} />
        </Bloco>
      </div>
    </section>
  );
}

function Bloco({
  icone,
  titulo,
  children,
}: {
  icone: NomeDoIcone;
  titulo: string;
  children: ReactNode;
}) {
  return (
    <section aria-label={titulo} className={cn(BLOCO_DA_COLUNA, "space-y-3 p-4")}>
      <h3 className="flex items-center gap-2 text-sm font-semibold text-foreground">
        <Icone nome={icone} className="size-4 text-(--calc-titulo)" />
        {titulo}
      </h3>
      {children}
    </section>
  );
}

// datas, valores e números curtos ficam dois por linha; opção, texto e lista ocupam a linha
// as partes (autor e réu) também ficam lado a lado
const CURTOS = new Set(["data", "mes", "moeda", "percentual", "inteiro", "decimal"]);
const PARTES = new Set(["autor", "reu"]);

function largura(item: ItemDoGrupo): string {
  if (item.tipo !== "campo") return "col-span-2";
  if (CURTOS.has(item.campo.tipo) || PARTES.has(item.campo.chave)) return "col-span-1";
  return "col-span-2";
}

function Campos({ campos, p }: { campos: CampoDoCalculo[]; p: Planilha }) {
  return (
    <div className="grid grid-cols-2 gap-x-3 gap-y-3">
      {itensDoGrupo(campos, p.valores).map((item) => (
        <div key={chaveDoItem(item)} className={cn("min-w-0", largura(item))}>
          <ItemDoFormulario item={item} valores={p.valores} erros={p.erros} aoMudar={p.mudar} />
        </div>
      ))}
    </div>
  );
}

function IndicesDesatualizados({ catalogo }: { catalogo: CatalogoDeCalculos }) {
  if (!catalogo.indicesDesatualizados) return null;
  return (
    <p role="status" className="rounded-md bg-atencao-fundo px-3 py-2 text-xs text-atencao">
      Os índices do Banco Central estão desatualizados
      {catalogo.ultimoMesDeIndices != null &&
        ` (o último mês importado é ${mesNumerico(catalogo.ultimoMesDeIndices)})`}
      . A conta não passa desse mês.
    </p>
  );
}

function Observacoes({ p }: { p: Planilha }) {
  return (
    <div className="space-y-1">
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
        className="w-full resize-y rounded-lg border border-input bg-background px-3 py-2 text-sm placeholder:text-muted-foreground focus-visible:border-ring focus-visible:outline-none"
      />
      <p className="text-right text-[11px] text-muted-foreground tabular-nums">
        {p.observacoes.length} de {LIMITE_DAS_OBSERVACOES}
      </p>
    </div>
  );
}
