import { useState } from "react";

import { Button } from "@/ui/button";

import { useArquivarMaterial, useIndexarDeNovo, type Material } from "../api/conhecimento";
import { dataNoAr, mensagemDoErro, podeIndexarDeNovo, situacaoEmFrase, TIPOS } from "../formatacao";
import { rotuloDaArea } from "./campos";
import { EditarMaterial } from "./editar-material";
import { EstadoDoMaterial } from "./estado-do-material";
import { MudarSituacao } from "./mudar-situacao";

export const COLUNAS =
  "grid gap-x-6 gap-y-1 md:grid-cols-[minmax(0,1fr)_6rem_minmax(0,1.2fr)_9rem_4rem_8rem_auto] md:items-start";

type Painel = "nenhum" | "editar" | "situacao" | "arquivar";

export function LinhaDoMaterial({ material, admin }: { material: Material; admin: boolean }) {
  const [painel, setPainel] = useState<Painel>("nenhum");
  const fechar = () => setPainel("nenhum");
  const podeMudar = admin && material.estado !== "arquivada" && painel === "nenhum";
  return (
    <li className="py-1.5">
      <div className={COLUNAS}>
        <div className="min-w-0">
          <p className="truncate text-sm font-medium">
            {material.nome}
            {material.restritaDirecao && (
              <span className="ml-2 rounded border px-1.5 text-xs font-normal text-muted-foreground">
                Direção
              </span>
            )}
            {!material.restritaDirecao &&
              material.areas.map((area) => (
                <span
                  key={area}
                  className="ml-2 rounded border px-1.5 text-xs font-normal text-muted-foreground"
                >
                  {rotuloDaArea(area)}
                </span>
              ))}
          </p>
          {material.nomeArquivo !== undefined && (
            <p className="truncate text-xs text-muted-foreground">{material.nomeArquivo}</p>
          )}
        </div>
        <p className="text-sm">{TIPOS[material.tipo]}</p>
        <EstadoDoMaterial material={material} />
        <p className="text-sm">
          {situacaoEmFrase(material)}
          {podeMudar && (
            <button
              type="button"
              aria-label={`Mudar situação de ${material.nome}`}
              className="ml-2 text-xs text-muted-foreground underline underline-offset-2 hover:text-foreground"
              onClick={() => setPainel("situacao")}
            >
              Mudar
            </button>
          )}
        </p>
        <p className="text-sm tabular-nums md:text-right">{material.trechos ?? "—"}</p>
        <p className="text-sm text-muted-foreground tabular-nums">{dataNoAr(material)}</p>
        {podeMudar && <Acoes material={material} aoEscolher={setPainel} />}
      </div>
      {painel === "editar" && <EditarMaterial material={material} aoFechar={fechar} />}
      {painel === "situacao" && <MudarSituacao material={material} aoFechar={fechar} />}
      {painel === "arquivar" && <ConfirmarArquivar material={material} aoFechar={fechar} />}
    </li>
  );
}

function Acoes({ material, aoEscolher }: { material: Material; aoEscolher: (p: Painel) => void }) {
  const indexar = useIndexarDeNovo(material.id);
  return (
    <div className="flex flex-col gap-1 md:items-end">
      <div className="flex flex-wrap gap-1">
        {podeIndexarDeNovo(material) && (
          <Button
            variante="contorno"
            disabled={indexar.isPending}
            aria-label={`Indexar de novo ${material.nome}`}
            onClick={() => indexar.mutate()}
          >
            {indexar.isPending ? "Pedindo…" : "Indexar de novo"}
          </Button>
        )}
        <Button
          variante="fantasma"
          aria-label={`Arquivar ${material.nome}`}
          onClick={() => aoEscolher("arquivar")}
        >
          Arquivar
        </Button>
      </div>
      {indexar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDoErro(indexar.error, "Não foi possível pedir a leitura de novo.")}
        </p>
      )}
    </div>
  );
}

function ConfirmarArquivar({ material, aoFechar }: { material: Material; aoFechar: () => void }) {
  const arquivar = useArquivarMaterial(material.id);
  return (
    <div className="mt-3 max-w-xl space-y-2 border-l-2 border-atencao pl-3">
      <p className="text-sm">
        Arquivar {material.nome}? O Caco deixa de consultar este material na hora.
      </p>
      {arquivar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(arquivar.error, "Não foi possível arquivar. Tente de novo.")}
        </p>
      )}
      <div className="flex gap-2">
        <Button disabled={arquivar.isPending} onClick={() => arquivar.mutate()}>
          {arquivar.isPending ? "Arquivando…" : "Arquivar material"}
        </Button>
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </div>
  );
}
