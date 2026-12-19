import { type Area, type Colaborador, useDefinirAreas } from "../api/equipe";

export const AREAS = [
  ["juridico", "Jurídico"],
  ["comercial", "Comercial"],
  ["marketing", "Marketing"],
  ["financeiro", "Financeiro"],
  ["atendimento", "Atendimento"],
] as const satisfies readonly (readonly [Area, string])[];

export function rotuloDaArea(area: Area) {
  return AREAS.find(([a]) => a === area)?.[1] ?? area;
}

// admin marca as áreas da pessoa; cada clique salva na hora
export function AreasDoColaborador({ pessoa }: { pessoa: Colaborador }) {
  const definir = useDefinirAreas(pessoa.id);
  const atuais =
    definir.isPending && definir.variables ? definir.variables : pessoa.areas;
  function alternar(area: Area, marcada: boolean) {
    definir.mutate(
      marcada ? [...atuais, area] : atuais.filter((a) => a !== area),
    );
  }
  return (
    <fieldset className="mt-2 space-y-1">
      <legend className="text-xs text-muted-foreground">Áreas</legend>
      <div className="flex flex-wrap gap-x-3 gap-y-1">
        {AREAS.map(([area, rotulo]) => (
          <label key={area} className="flex items-center gap-1.5 text-xs">
            <input
              type="checkbox"
              checked={atuais.includes(area)}
              disabled={definir.isPending}
              onChange={(e) => alternar(area, e.target.checked)}
            />
            {rotulo}
          </label>
        ))}
      </div>
      {definir.isError && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível salvar as áreas. Tente de novo.
        </p>
      )}
    </fieldset>
  );
}
