import { useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useRespostas } from "../api/respostas";
import { FormularioDeResposta } from "./formulario-de-resposta";
import { LinhaDaResposta } from "./linha-da-resposta";

// gestor = gestor ou admin: cria, edita e apaga as do escritório (spec 059, regra 9)
export function TelaDeRespostasRapidas({ gestor }: { gestor: boolean }) {
  const consulta = useRespostas();
  const [criando, setCriando] = useState(false);
  return (
    <main className="max-w-6xl space-y-3 px-4 pt-3 pb-4">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h1 className="text-xl font-semibold">Respostas rápidas</h1>
        {!criando && <Button onClick={() => setCriando(true)}>Nova resposta</Button>}
      </div>
      {criando && <FormularioDeResposta gestor={gestor} aoFechar={() => setCriando(false)} />}
      <AvisoDeFalha consulta={consulta} />
      {consulta.isPending ? (
        <Carregando rotulo="Lendo as respostas rápidas">
          <Esqueleto className="h-40 w-full" />
        </Carregando>
      ) : consulta.isLoadingError ? (
        <EstadoErro
          mensagem="Não foi possível ler as respostas rápidas."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.length === 0 ? (
        <EstadoVazio titulo="Nenhuma resposta rápida">
          No campo de resposta da caixa, digite / para usar as que criar aqui.
        </EstadoVazio>
      ) : (
        <ul className="divide-y border-y">
          {consulta.data.map((r) => (
            <LinhaDaResposta key={r.id} resposta={r} gestor={gestor} />
          ))}
        </ul>
      )}
    </main>
  );
}
