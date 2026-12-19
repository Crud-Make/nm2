import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import type { Area } from "../api/conhecimento";

export const AREA =
  "w-full rounded-lg border border-input bg-card px-3 py-2 font-mono text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";

export const FORMATO_DO_FAQ =
  "## Pergunta: Quais documentos levo?\n## Resposta: RG, CPF e comprovante de residência.";

export function CampoNome({
  id,
  valor,
  aoMudar,
}: {
  id: string;
  valor: string;
  aoMudar: (v: string) => void;
}) {
  return (
    <div className="space-y-1">
      <Label htmlFor={id}>Nome</Label>
      <Input
        id={id}
        value={valor}
        maxLength={200}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}

interface PropsDoTexto {
  id: string;
  rotulo: string;
  valor: string;
  faq: boolean;
  aoMudar: (v: string) => void;
}

export function CampoTexto({ id, rotulo, valor, faq, aoMudar }: PropsDoTexto) {
  return (
    <div className="space-y-1">
      <Label htmlFor={id}>{rotulo}</Label>
      {faq && (
        <p className="text-xs text-muted-foreground">
          Uma pergunta por bloco, neste formato:
          <code className="mt-1 block whitespace-pre-wrap">
            {FORMATO_DO_FAQ}
          </code>
        </p>
      )}
      <textarea
        id={id}
        rows={10}
        className={AREA}
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}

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

interface PropsDoAcesso {
  id: string;
  soDirecao: boolean;
  aoMudarDirecao: (v: boolean) => void;
  areas: Area[];
  aoMudarAreas: (v: Area[]) => void;
}

// nenhuma área marcada = toda a equipe consulta; "Só a direção" vale por cima das áreas
export function CampoQuemConsulta({
  id,
  soDirecao,
  aoMudarDirecao,
  areas,
  aoMudarAreas,
}: PropsDoAcesso) {
  function alternar(area: Area, marcada: boolean) {
    aoMudarAreas(marcada ? [...areas, area] : areas.filter((a) => a !== area));
  }
  return (
    <fieldset className="space-y-2">
      <legend className="text-sm font-medium">Quem pode consultar</legend>
      <label
        htmlFor={`${id}-direcao`}
        className="flex items-center gap-2 text-sm"
      >
        <input
          id={`${id}-direcao`}
          type="checkbox"
          checked={soDirecao}
          onChange={(e) => aoMudarDirecao(e.target.checked)}
        />
        Só a direção
      </label>
      <div className="flex flex-wrap gap-x-4 gap-y-1">
        {AREAS.map(([area, rotulo]) => (
          <label
            key={area}
            htmlFor={`${id}-${area}`}
            className="flex items-center gap-2 text-sm aria-disabled:text-muted-foreground"
            aria-disabled={soDirecao}
          >
            <input
              id={`${id}-${area}`}
              type="checkbox"
              disabled={soDirecao}
              checked={areas.includes(area)}
              onChange={(e) => alternar(area, e.target.checked)}
            />
            {rotulo}
          </label>
        ))}
      </div>
      <p className="text-xs text-muted-foreground">
        {soDirecao
          ? "Só a direção consulta."
          : areas.length === 0
            ? "Nenhuma área marcada: toda a equipe consulta."
            : "Só quem é das áreas marcadas consulta."}
      </p>
    </fieldset>
  );
}
