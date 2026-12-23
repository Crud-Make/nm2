import { useEffect, useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import {
  MAXIMO_DE_ARTIGOS,
  mesmoArtigo,
  useNormas,
  type ArtigoEscolhido,
} from "../api/legislacao";
import { ArtigosAchados } from "./artigos-achados";

const ESPERA_DA_BUSCA_MS = 400;

interface Props {
  escolhidos: ArtigoEscolhido[];
  aoMudar: (artigos: ArtigoEscolhido[]) => void;
}

// a busca espera a pessoa parar de digitar (a rota aceita 60 por minuto)
function useAtrasado(valor: string): string {
  const [atrasado, setAtrasado] = useState(valor);
  useEffect(() => {
    const espera = setTimeout(() => setAtrasado(valor), ESPERA_DA_BUSCA_MS);
    return () => clearTimeout(espera);
  }, [valor]);
  return atrasado;
}

// artigos do acervo que a minuta cita como conferidos (spec 056, item 18)
export function LegislacaoDoPedido({ escolhidos, aoMudar }: Props) {
  const [busca, setBusca] = useState("");
  const [norma, setNorma] = useState("");
  const termo = useAtrasado(busca);
  return (
    <fieldset className="space-y-2">
      <legend className="text-sm font-medium">Legislação</legend>
      <p className="text-sm text-muted-foreground">
        Os artigos postos no contexto entram com o texto da lei. Outra lei
        citada vem marcada [CONFERIR].
      </p>
      <div className="flex flex-wrap gap-2">
        <div className="min-w-48 flex-1 space-y-1">
          <Label htmlFor="busca-da-legislacao">Buscar artigos</Label>
          <Input
            id="busca-da-legislacao"
            maxLength={200}
            placeholder="Palavras do artigo, como dano moral"
            value={busca}
            onChange={(e) => setBusca(e.target.value)}
          />
        </div>
        <FiltroDaNorma valor={norma} aoMudar={setNorma} />
      </div>
      <ArtigosAchados
        busca={termo}
        norma={norma}
        escolhidos={escolhidos}
        aoMudar={aoMudar}
      />
      <Escolhidos escolhidos={escolhidos} aoMudar={aoMudar} />
    </fieldset>
  );
}

function FiltroDaNorma({
  valor,
  aoMudar,
}: {
  valor: string;
  aoMudar: (norma: string) => void;
}) {
  const normas = useNormas();
  return (
    <div className="space-y-1">
      <Label htmlFor="norma-da-legislacao">Norma</Label>
      <select
        id="norma-da-legislacao"
        className="h-8 w-full rounded-md border border-input bg-card px-2.5 text-sm"
        value={valor}
        disabled={!normas.isSuccess}
        onChange={(e) => aoMudar(e.target.value)}
      >
        <option value="">
          {normas.isPending
            ? "Lendo as normas…"
            : normas.isError
              ? "Não foi possível ler as normas"
              : "Todas as normas"}
        </option>
        {normas.data?.map((n) => (
          <option key={n.id} value={n.apelido}>
            {n.apelido} · {n.nomeOficial}
          </option>
        ))}
      </select>
    </div>
  );
}

function Escolhidos({ escolhidos, aoMudar }: Props) {
  if (escolhidos.length === 0) return null;
  return (
    <div className="space-y-1">
      <p className="text-sm font-medium tabular-nums">
        No contexto: {escolhidos.length} de até {MAXIMO_DE_ARTIGOS} artigos
      </p>
      <ul aria-label="Artigos no contexto" className="divide-y border-y">
        {escolhidos.map((a) => (
          <li
            key={`${a.norma} ${a.numero}`}
            className="flex items-center gap-2 py-1 text-sm"
          >
            <span className="min-w-0 flex-1 truncate">
              {a.norma} {a.numero}
            </span>
            <Button
              variante="fantasma"
              className="h-8"
              aria-label={`Tirar ${a.norma} ${a.numero} do contexto`}
              onClick={() =>
                aoMudar(escolhidos.filter((e) => !mesmoArtigo(e, a)))
              }
            >
              Tirar
            </Button>
          </li>
        ))}
      </ul>
    </div>
  );
}
