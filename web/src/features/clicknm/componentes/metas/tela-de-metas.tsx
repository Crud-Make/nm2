import { useState } from "react";

import { Button } from "@/ui/button";

import type { FiltroDeMetas } from "../../api/metas";
import { CartoesDeMetas } from "./cartoes-de-metas";
import { FormularioDeMeta } from "./formulario-de-meta";
import { MetaAberta } from "./meta-aberta";
import { BOTAO_PEQUENO } from "./partes";
import { PastasDeMetas, type Escolha } from "./pastas-de-metas";

type Vista = { tipo: "cartoes" } | { tipo: "nova" } | { tipo: "meta"; id: string };

function filtroDe(escolha: Escolha, arquivadas: boolean): FiltroDeMetas {
  const soArquivadas = arquivadas ? { arquivadas: true } : {};
  if (escolha.tipo === "sem") return { semPasta: true, ...soArquivadas };
  if (escolha.tipo === "pasta") return { pastaId: escolha.id, ...soArquivadas };
  return soArquivadas;
}

// metas do ClickNM (055-H): pastas à esquerda; cartões, a meta aberta ou o formulário à direita
export function TelaDeMetas(p: { podeGerir: boolean }) {
  const [escolha, setEscolha] = useState<Escolha>({ tipo: "todas" });
  const [arquivadas, setArquivadas] = useState(false);
  const [vista, setVista] = useState<Vista>({ tipo: "cartoes" });
  const voltar = () => setVista({ tipo: "cartoes" });
  const escolher = (nova: Escolha) => {
    setEscolha(nova);
    voltar();
  };
  return (
    <section aria-label="Metas" className="flex flex-col gap-4 md:flex-row">
      <PastasDeMetas escolha={escolha} aoEscolher={escolher} podeGerir={p.podeGerir} />
      <div className="min-w-0 flex-1">
        {vista.tipo === "meta" && <MetaAberta key={vista.id} id={vista.id} aoVoltar={voltar} />}
        {vista.tipo === "nova" && (
          <FormularioDeMeta
            {...(escolha.tipo === "pasta" ? { pastaInicial: escolha.id } : {})}
            aoGravar={(meta) => setVista({ tipo: "meta", id: meta.id })}
            aoCancelar={voltar}
          />
        )}
        {vista.tipo === "cartoes" && (
          <Cartoes
            filtro={filtroDe(escolha, arquivadas)}
            arquivadas={arquivadas}
            aoArquivadas={setArquivadas}
            aoVista={setVista}
          />
        )}
      </div>
    </section>
  );
}

function Cartoes(p: {
  filtro: FiltroDeMetas;
  arquivadas: boolean;
  aoArquivadas: (arquivadas: boolean) => void;
  aoVista: (vista: Vista) => void;
}) {
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-3 text-[13px]">
        <h2 className="text-base font-medium">Metas</h2>
        <label className="flex items-center gap-1.5 text-texto-2">
          <input
            type="checkbox"
            checked={p.arquivadas}
            onChange={(e) => p.aoArquivadas(e.target.checked)}
          />
          Só as arquivadas
        </label>
        <Button className={`${BOTAO_PEQUENO} ml-auto`} onClick={() => p.aoVista({ tipo: "nova" })}>
          Criar meta
        </Button>
      </div>
      <CartoesDeMetas filtro={p.filtro} aoAbrir={(id) => p.aoVista({ tipo: "meta", id })} />
    </div>
  );
}
