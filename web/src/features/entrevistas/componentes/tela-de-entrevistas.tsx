import { useState } from "react";

import { Button } from "@/ui/button";

import { useCandidatos } from "../api/candidatos";
import { Cadastro } from "./cadastro";
import { Detalhe } from "./detalhe";
import { FiltrosDaLista, consultaDe, temFiltro, type Filtros } from "./filtros";
import { Lista } from "./lista";

const INICIAL: Filtros = { busca: "", pagina: 1 };

export function TelaDeEntrevistas({ admin }: { admin: boolean }) {
  const [filtros, setFiltros] = useState<Filtros>(INICIAL);
  const [cadastrando, setCadastrando] = useState(false);
  const [aberto, setAberto] = useState<string>();
  const consulta = useCandidatos(consultaDe(filtros));
  const aoMudar = (parcial: Partial<Filtros>) =>
    setFiltros((atual) => ({ ...atual, ...parcial, pagina: parcial.pagina ?? 1 }));
  return (
    <main className="mx-auto h-full max-w-3xl space-y-6 overflow-y-auto p-4 md:px-8 md:py-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold">Entrevistas</h1>
          <p className="text-sm text-muted-foreground">Cadastro de candidatos e entrevistas</p>
        </div>
        <Button onClick={() => setCadastrando(true)}>Cadastrar candidato</Button>
      </div>
      <FiltrosDaLista filtros={filtros} aoMudar={aoMudar} />
      <Lista
        consulta={consulta}
        buscando={temFiltro(filtros)}
        pagina={filtros.pagina}
        aoPagina={(pagina) => aoMudar({ pagina })}
        aoAbrir={setAberto}
      />
      {cadastrando && <Cadastro aoFechar={() => setCadastrando(false)} />}
      {aberto !== undefined && (
        <Detalhe id={aberto} admin={admin} aoFechar={() => setAberto(undefined)} />
      )}
    </main>
  );
}
