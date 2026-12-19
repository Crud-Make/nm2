import { useState } from "react";

import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { type TipoEvento, useColaboradores, useContatos } from "../../api/evento";

export const TIPOS: { valor: TipoEvento; rotulo: string }[] = [
  { valor: "tarefa", rotulo: "Tarefa" },
  { valor: "ligacao", rotulo: "Ligação" },
  { valor: "reuniao", rotulo: "Reunião" },
  { valor: "compromisso", rotulo: "Compromisso" },
  { valor: "audiencia", rotulo: "Audiência" },
];
const DURACOES = [15, 30, 45, 60, 90, 120];

export interface Valores {
  tipo: TipoEvento;
  responsavelId: string;
  contatoId: string;
  titulo: string;
  data: string;
  hora: string;
  duracaoMin: number;
  linkReuniao: string;
}

export type CampoComErro = "titulo" | "data";

interface Props {
  v: Valores;
  mudar: (m: Partial<Valores>) => void;
  erro?: CampoComErro;
}

const SELECT = "h-9 w-full rounded-md border border-input bg-card px-2 text-sm";

export function CamposDoEvento({ v, mudar, erro }: Props) {
  const equipe = useColaboradores();
  return (
    <div className="grid grid-cols-2 gap-3">
      <Campo id="ev-tipo" rotulo="Tipo">
        <select
          id="ev-tipo"
          className={SELECT}
          value={v.tipo}
          onChange={(e) =>
            mudar({ tipo: TIPOS.find((t) => t.valor === e.target.value)?.valor ?? "tarefa" })
          }
        >
          {TIPOS.map((t) => (
            <option key={t.valor} value={t.valor}>
              {t.rotulo}
            </option>
          ))}
        </select>
      </Campo>
      <Campo id="ev-resp" rotulo="Responsável">
        <select
          id="ev-resp"
          className={SELECT}
          value={v.responsavelId}
          onChange={(e) => mudar({ responsavelId: e.target.value })}
        >
          <option value="">Sem responsável</option>
          {equipe.data?.map((u) => (
            <option key={u.id} value={u.id}>
              {u.nome}
            </option>
          ))}
        </select>
      </Campo>
      <div className="col-span-2">
        <Contato contatoId={v.contatoId} mudar={(contatoId) => mudar({ contatoId })} />
      </div>
      <Campo
        id="ev-titulo"
        rotulo="Título"
        largo
        erro={erro === "titulo" ? "Informe o título." : undefined}
      >
        <Input
          id="ev-titulo"
          value={v.titulo}
          aria-invalid={erro === "titulo"}
          aria-describedby={erro === "titulo" ? "ev-titulo-erro" : undefined}
          onChange={(e) => mudar({ titulo: e.target.value })}
        />
      </Campo>
      <Campo id="ev-data" rotulo="Data" erro={erro === "data" ? "Informe a data." : undefined}>
        <Input
          id="ev-data"
          type="date"
          value={v.data}
          aria-invalid={erro === "data"}
          aria-describedby={erro === "data" ? "ev-data-erro" : undefined}
          onChange={(e) => mudar({ data: e.target.value })}
        />
      </Campo>
      <Campo id="ev-hora" rotulo="Hora">
        <Input
          id="ev-hora"
          type="time"
          value={v.hora}
          onChange={(e) => mudar({ hora: e.target.value })}
        />
      </Campo>
      <Campo id="ev-duracao" rotulo="Duração">
        <select
          id="ev-duracao"
          className={SELECT}
          value={v.duracaoMin}
          onChange={(e) => mudar({ duracaoMin: Number(e.target.value) })}
        >
          {DURACOES.map((d) => (
            <option key={d} value={d}>
              {d} min
            </option>
          ))}
        </select>
      </Campo>
      <Campo id="ev-link" rotulo="Link da reunião">
        <Input
          id="ev-link"
          type="url"
          value={v.linkReuniao}
          onChange={(e) => mudar({ linkReuniao: e.target.value })}
        />
      </Campo>
    </div>
  );
}

interface CampoProps {
  id: string;
  rotulo: string;
  largo?: boolean;
  erro?: string;
  children: React.ReactNode;
}

function Campo({ id, rotulo, largo, erro, children }: CampoProps) {
  return (
    <div className={`flex flex-col gap-1.5 ${largo ? "col-span-2" : ""}`}>
      <Label htmlFor={id}>{rotulo}</Label>
      {children}
      {erro !== undefined && (
        <p id={`${id}-erro`} className="text-xs text-destructive">
          {erro}
        </p>
      )}
    </div>
  );
}

// "Com quem vai ser": busca por nome a partir de 2 letras (PersonCombobox do NM ONE)
function Contato({ contatoId, mudar }: { contatoId: string; mudar: (id: string) => void }) {
  const [busca, setBusca] = useState("");
  const [nome, setNome] = useState("");
  const achados = useContatos(busca);
  if (contatoId !== "") {
    return (
      <div className="flex items-center justify-between rounded-md border border-input px-3 py-2 text-sm">
        <span>Com {nome === "" ? "o contato vinculado" : nome}</span>
        <button type="button" className="text-texto-2 underline" onClick={() => mudar("")}>
          Remover
        </button>
      </div>
    );
  }
  return (
    <Campo id="ev-contato" rotulo="Com quem vai ser">
      <Input
        id="ev-contato"
        placeholder="Buscar contato"
        value={busca}
        onChange={(e) => setBusca(e.target.value)}
      />
      {achados.data !== undefined && (
        <ul className="rounded-md border border-input text-sm">
          {achados.data.length === 0 && (
            <li className="px-3 py-2 text-texto-2">Nenhum contato encontrado.</li>
          )}
          {achados.data.map((c) => (
            <li key={c.id}>
              <button
                type="button"
                className="w-full px-3 py-2 text-left hover:bg-pairar"
                onClick={() => {
                  setNome(c.nome || "Sem nome");
                  mudar(c.id);
                }}
              >
                {c.nome || "Sem nome"}
              </button>
            </li>
          ))}
        </ul>
      )}
    </Campo>
  );
}
