import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useCalendarios, useEscolherCalendario } from "../api/agenda";

export function EscolhaDoCalendario({ atual }: { atual: string | undefined }) {
  const consulta = useCalendarios(true);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo os calendários">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler os calendários da conta."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) {
    return <EstadoVazio titulo="A conta do Google não tem calendário." />;
  }
  const inicial = atual ?? (consulta.data.find((c) => c.principal) ?? consulta.data[0])?.id ?? "";
  return <Formulario calendarios={consulta.data} inicial={inicial} atual={atual} />;
}

interface FormularioProps {
  calendarios: { id: string; nome: string; principal: boolean }[];
  inicial: string;
  atual: string | undefined;
}

function Formulario({ calendarios, inicial, atual }: FormularioProps) {
  const [escolhido, setEscolhido] = useState(inicial);
  const escolher = useEscolherCalendario();
  return (
    <form
      className="space-y-3"
      onSubmit={(evento) => {
        evento.preventDefault();
        escolher.mutate(escolhido);
      }}
    >
      <fieldset className="space-y-1">
        <legend className="mb-2 text-sm font-medium">Calendário do escritório</legend>
        {calendarios.map((calendario) => (
          <label key={calendario.id} className="flex items-center gap-2 text-sm">
            <input
              type="radio"
              name="calendario"
              value={calendario.id}
              checked={escolhido === calendario.id}
              onChange={() => setEscolhido(calendario.id)}
            />
            {calendario.nome}
            {calendario.principal && <span className="text-muted-foreground">(principal)</span>}
          </label>
        ))}
      </fieldset>
      <div className="flex items-center gap-3">
        <Button type="submit" disabled={escolher.isPending || escolhido === atual}>
          {escolher.isPending ? "Salvando…" : "Usar este calendário"}
        </Button>
        {escolher.isError && (
          <p role="alert" className="text-sm text-destructive">
            Não foi possível salvar. Tente de novo.
          </p>
        )}
      </div>
    </form>
  );
}
