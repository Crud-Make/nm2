import { useState } from "react";

import { Button } from "@/ui/button";

import {
  useArquivarMaterial,
  useIndexarDeNovo,
  type Material,
} from "../api/conhecimento";
import {
  dataNoAr,
  mensagemDoErro,
  podeIndexarDeNovo,
  TIPOS,
} from "../formatacao";
import { rotuloDaArea } from "./campos";
import { EditarMaterial } from "./editar-material";
import { EstadoDoMaterial } from "./estado-do-material";

export const COLUNAS =
  "grid gap-x-6 gap-y-1 md:grid-cols-[minmax(0,1fr)_6rem_minmax(0,1.2fr)_4rem_8rem_auto] md:items-start";

type Painel = "nenhum" | "editar" | "arquivar";

export function LinhaDoMaterial({
  material,
  admin,
}: {
  material: Material;
  admin: boolean;
}) {
  const [painel, setPainel] = useState<Painel>("nenhum");
  const fechar = () => setPainel("nenhum");
  return (
    <li className="py-3">
      <div className={COLUNAS}>
        <div className="min-w-0">
          <p className="truncate font-medium">
            {material.nome}
            {material.restritaDirecao && (
              <span className="ml-2 rounded border px-1.5 py-0.5 text-xs font-normal text-muted-foreground">
                Direção
              </span>
            )}
            {!material.restritaDirecao &&
              material.areas.map((area) => (
                <span
                  key={area}
                  className="ml-2 rounded border px-1.5 py-0.5 text-xs font-normal text-muted-foreground"
                >
                  {rotuloDaArea(area)}
                </span>
              ))}
          </p>
          {material.nomeArquivo !== undefined && (
            <p className="truncate text-xs text-muted-foreground">
              {material.nomeArquivo}
            </p>
          )}
        </div>
        <p className="text-sm">{TIPOS[material.tipo]}</p>
        <EstadoDoMaterial material={material} />
        <p className="text-sm tabular-nums md:text-right">
          {material.trechos ?? "—"}
        </p>
        <p className="text-sm text-muted-foreground tabular-nums">
          {dataNoAr(material)}
        </p>
        {admin && material.estado !== "arquivada" && painel === "nenhum" && (
          <Acoes material={material} aoEscolher={setPainel} />
        )}
      </div>
      {painel === "editar" && (
        <EditarMaterial material={material} aoFechar={fechar} />
      )}
      {painel === "arquivar" && (
        <ConfirmarArquivar material={material} aoFechar={fechar} />
      )}
    </li>
  );
}

function Acoes({
  material,
  aoEscolher,
}: {
  material: Material;
  aoEscolher: (p: Painel) => void;
}) {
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
          {mensagemDoErro(
            indexar.error,
            "Não foi possível pedir a leitura de novo.",
          )}
        </p>
      )}
    </div>
  );
}

function ConfirmarArquivar({
  material,
  aoFechar,
}: {
  material: Material;
  aoFechar: () => void;
}) {
  const arquivar = useArquivarMaterial(material.id);
  return (
    <div className="mt-3 max-w-xl space-y-2 border-l-2 border-atencao pl-3">
      <p className="text-sm">
        Arquivar {material.nome}? O Caco deixa de consultar este material na
        hora.
      </p>
      {arquivar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(
            arquivar.error,
            "Não foi possível arquivar. Tente de novo.",
          )}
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
