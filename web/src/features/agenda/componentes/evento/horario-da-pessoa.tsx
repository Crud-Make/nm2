import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  type Faixa,
  useDisponibilidade,
  useSalvarDisponibilidade,
} from "../../api/disponibilidade";
import { useColaboradores } from "../../api/evento";

const DIAS = ["Dom", "Seg", "Ter", "Qua", "Qui", "Sex", "Sáb"];

// horário de trabalho por pessoa (NM ONE AvailabilitySettings): substitui o do escritório nos horários livres e no link
export function HorarioDaPessoa({ admin, euId }: { admin: boolean; euId: string }) {
  const [pessoa, setPessoa] = useState(euId);
  const equipe = useColaboradores();
  const consulta = useDisponibilidade(pessoa);
  return (
    <section aria-labelledby="titulo-horario-pessoa" className="space-y-3">
      <h2 id="titulo-horario-pessoa" className="text-base font-semibold">
        Horário de trabalho
      </h2>
      <p className="text-sm text-muted-foreground">
        Sem faixas, vale o horário do escritório. Com faixas, os horários livres e o link de
        agendamento usam estas.
      </p>
      {admin && (
        <label className="block text-sm">
          Pessoa
          <select
            className="mt-1 h-8 w-full rounded-md border bg-background px-2"
            value={pessoa}
            onChange={(e) => setPessoa(e.target.value)}
          >
            {(equipe.data ?? [{ id: euId, nome: "Eu" }]).map((u) => (
              <option key={u.id} value={u.id}>
                {u.nome}
              </option>
            ))}
          </select>
        </label>
      )}
      {consulta.isPending && (
        <Carregando rotulo="Lendo o horário de trabalho">
          <Esqueleto className="h-24 w-full" />
        </Carregando>
      )}
      {consulta.isError && (
        <EstadoErro
          mensagem="Não foi possível ler o horário de trabalho."
          aoTentar={() => void consulta.refetch()}
        />
      )}
      {consulta.isSuccess && <Editor key={pessoa} usuarioId={pessoa} inicial={consulta.data} />}
    </section>
  );
}

function Editor({ usuarioId, inicial }: { usuarioId: string; inicial: Faixa[] }) {
  const [faixas, setFaixas] = useState(inicial);
  const salvar = useSalvarDisponibilidade(usuarioId);
  const mudar = (i: number, f: Partial<Faixa>) =>
    setFaixas((fs) => fs.map((x, j) => (j === i ? { ...x, ...f } : x)));
  return (
    <div className="space-y-2">
      {faixas.length === 0 && (
        <p className="text-sm text-muted-foreground">Usando o horário do escritório.</p>
      )}
      {faixas.map((f, i) => (
        <div key={i} className="flex items-center gap-2">
          <select
            aria-label="Dia"
            className="h-8 rounded-md border bg-background px-2 text-sm"
            value={f.diaSemana}
            onChange={(e) => mudar(i, { diaSemana: Number(e.target.value) })}
          >
            {DIAS.map((d, n) => (
              <option key={d} value={n}>
                {d}
              </option>
            ))}
          </select>
          <input
            type="time"
            aria-label="Início"
            className="h-8 rounded-md border bg-background px-2 text-sm"
            value={f.de}
            onChange={(e) => mudar(i, { de: e.target.value })}
          />
          <input
            type="time"
            aria-label="Fim"
            className="h-8 rounded-md border bg-background px-2 text-sm"
            value={f.ate}
            onChange={(e) => mudar(i, { ate: e.target.value })}
          />
          <Button
            variante="fantasma"
            className="h-8"
            onClick={() => setFaixas((fs) => fs.filter((_, j) => j !== i))}
          >
            Tirar
          </Button>
        </div>
      ))}
      <div className="flex gap-2">
        <Button
          variante="contorno"
          className="h-8"
          disabled={faixas.length >= 20}
          onClick={() => setFaixas((fs) => [...fs, { diaSemana: 1, de: "08:00", ate: "18:00" }])}
        >
          Acrescentar faixa
        </Button>
        <Button className="h-8" disabled={salvar.isPending} onClick={() => salvar.mutate(faixas)}>
          Salvar horário
        </Button>
      </div>
      {salvar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível salvar: confira se as faixas do mesmo dia não se sobrepõem e se o início
          vem antes do fim.
        </p>
      )}
      {salvar.isSuccess && <p className="text-sm text-muted-foreground">Horário salvo.</p>}
    </div>
  );
}
