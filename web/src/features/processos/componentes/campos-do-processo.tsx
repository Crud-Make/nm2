import { useId, useState } from "react";

import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { SITUACOES } from "../formatacao";
import type { Processo, Situacao } from "../tipos";
import { SELECAO } from "./estilo";

// área, parte contrária, situação e segredo: os mesmos no cadastro e na edição da ficha
export function useCamposDoProcesso(
  inicial?: Partial<Pick<Processo, "area" | "parteContraria" | "situacao" | "segredoJustica">>,
) {
  const [area, setArea] = useState(inicial?.area ?? "");
  const [parteContraria, setParteContraria] = useState(inicial?.parteContraria ?? "");
  const [situacao, setSituacao] = useState<Situacao>(inicial?.situacao ?? "ativo");
  const [segredoJustica, setSegredoJustica] = useState(inicial?.segredoJustica ?? false);
  const corpo = {
    area: area.trim() === "" ? undefined : area.trim(),
    parteContraria: parteContraria.trim() === "" ? undefined : parteContraria.trim(),
    situacao,
    segredoJustica,
  };
  return {
    valores: { area, parteContraria, situacao, segredoJustica },
    mudar: { setArea, setParteContraria, setSituacao, setSegredoJustica },
    corpo,
  };
}

export function CamposDoProcesso({ campos }: { campos: ReturnType<typeof useCamposDoProcesso> }) {
  const id = useId();
  const { valores: v, mudar } = campos;
  return (
    <div className="grid max-w-2xl gap-4 sm:grid-cols-2">
      <div className="space-y-1">
        <Label htmlFor={`${id}-area`}>Área</Label>
        <Input
          id={`${id}-area`}
          maxLength={80}
          placeholder="Trabalhista, Previdenciário…"
          value={v.area}
          onChange={(e) => mudar.setArea(e.target.value)}
        />
      </div>
      <div className="space-y-1">
        <Label htmlFor={`${id}-parte`}>Parte contrária</Label>
        <Input
          id={`${id}-parte`}
          maxLength={200}
          value={v.parteContraria}
          onChange={(e) => mudar.setParteContraria(e.target.value)}
        />
      </div>
      <CampoSituacao id={`${id}-situacao`} valor={v.situacao} aoMudar={mudar.setSituacao} />
      <label className="flex items-center gap-2 self-end pb-2 text-sm">
        <input
          type="checkbox"
          checked={v.segredoJustica}
          onChange={(e) => mudar.setSegredoJustica(e.target.checked)}
        />
        Segredo de justiça
      </label>
    </div>
  );
}

function CampoSituacao(p: { id: string; valor: Situacao; aoMudar: (s: Situacao) => void }) {
  return (
    <div className="space-y-1">
      <Label htmlFor={p.id}>Situação</Label>
      <select
        id={p.id}
        className={SELECAO}
        value={p.valor}
        onChange={(e) => {
          const achada = SITUACOES.find(([s]) => s === e.target.value);
          if (achada !== undefined) p.aoMudar(achada[0]);
        }}
      >
        {SITUACOES.map(([valor, rotulo]) => (
          <option key={valor} value={valor}>
            {rotulo}
          </option>
        ))}
      </select>
    </div>
  );
}
