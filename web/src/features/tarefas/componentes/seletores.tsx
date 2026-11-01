import { useState } from "react";

import { useEquipe } from "../api/tarefas";
import { PRIORIDADES, type PrioridadeTarefa } from "../rotulos";
import { SELETOR } from "./campo";

export function SeletorDeResponsavel(p: { id?: string; inicial?: string; erro?: string }) {
  const equipe = useEquipe();
  const [valor, setValor] = useState(p.inicial ?? "");
  return (
    <select
      id={p.id ?? "responsavelId"}
      name="responsavelId"
      className={SELETOR}
      value={valor}
      aria-invalid={p.erro !== undefined}
      onChange={(e) => setValor(e.target.value)}
    >
      <option value="">Sem responsável</option>
      {(equipe.data ?? []).map((pessoa) => (
        <option key={pessoa.id} value={pessoa.id}>
          {pessoa.nome}
        </option>
      ))}
    </select>
  );
}

export function SeletorDePrioridade(p: { id?: string; inicial?: PrioridadeTarefa }) {
  return (
    <select
      id={p.id ?? "prioridade"}
      name="prioridade"
      className={SELETOR}
      defaultValue={p.inicial ?? "media"}
    >
      {(Object.entries(PRIORIDADES) as [PrioridadeTarefa, string][]).map(([valor, rotulo]) => (
        <option key={valor} value={valor}>
          {rotulo}
        </option>
      ))}
    </select>
  );
}
