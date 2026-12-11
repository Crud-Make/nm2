import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useApagarTese, useTeses, type TeseMinuta } from "../api/teses";
import { FormularioDaTese, mensagemDaTese } from "./formulario-da-tese";

type Tela = { tipo: "lista" } | { tipo: "formulario"; tese?: TeseMinuta };

// aba Teses do MinutoNM (spec 066-B): a IA recebe as que casam com o pedido ao gerar
export function TelaDeTeses() {
  const [tela, setTela] = useState<Tela>({ tipo: "lista" });
  const titulo =
    tela.tipo === "lista"
      ? "Teses"
      : tela.tese === undefined
        ? "Nova tese"
        : "Editar tese";
  return (
    <section aria-labelledby="titulo-teses" className="space-y-3">
      <h2 id="titulo-teses" className="text-base font-semibold">
        {titulo}
      </h2>
      {tela.tipo === "lista" ? (
        <ListaDeTeses
          aoCriar={() => setTela({ tipo: "formulario" })}
          aoEditar={(tese) => setTela({ tipo: "formulario", tese })}
        />
      ) : (
        <FormularioDaTese
          tese={tela.tese}
          aoTerminar={() => setTela({ tipo: "lista" })}
        />
      )}
    </section>
  );
}

function ListaDeTeses({
  aoCriar,
  aoEditar,
}: {
  aoCriar: () => void;
  aoEditar: (t: TeseMinuta) => void;
}) {
  const [busca, setBusca] = useState("");
  const consulta = useTeses("", busca);
  return (
    <div className="space-y-3">
      <div className="flex flex-wrap gap-2">
        <Button onClick={aoCriar}>Nova tese</Button>
        <Input
          aria-label="Buscar teses"
          placeholder="Buscar por palavras"
          className="max-w-xs"
          value={busca}
          onChange={(e) => setBusca(e.target.value)}
        />
      </div>
      {consulta.isPending ? (
        <Carregando rotulo="Lendo as teses">
          <Esqueleto className="h-12 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler as teses."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.length === 0 ? (
        <EstadoVazio titulo="Nenhuma tese">
          Crie aqui ou selecione um trecho na minuta e use "Salvar como tese".
          Ao gerar, a IA recebe as teses que casam com o pedido.
        </EstadoVazio>
      ) : (
        <ul className="divide-y border-y">
          {consulta.data.map((t) => (
            <LinhaDaTese key={t.id} tese={t} aoEditar={() => aoEditar(t)} />
          ))}
        </ul>
      )}
    </div>
  );
}

function LinhaDaTese({
  tese,
  aoEditar,
}: {
  tese: TeseMinuta;
  aoEditar: () => void;
}) {
  const apagar = useApagarTese();
  return (
    <li className="flex flex-wrap items-baseline gap-x-6 gap-y-1 py-2">
      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-medium">{tese.titulo}</p>
        <p className="truncate text-sm text-muted-foreground">{tese.texto}</p>
      </div>
      <p className="text-sm text-muted-foreground">{tese.area}</p>
      {tese.meu && (
        <div className="flex gap-2">
          <Button variante="contorno" className="h-8" onClick={aoEditar}>
            Editar
          </Button>
          <Button
            variante="fantasma"
            className="h-8"
            disabled={apagar.isPending}
            aria-label={`Apagar ${tese.titulo}`}
            onClick={() => apagar.mutate(tese.id)}
          >
            Apagar
          </Button>
        </div>
      )}
      {apagar.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          {mensagemDaTese(apagar.error, "apagar")}
        </p>
      )}
    </li>
  );
}
