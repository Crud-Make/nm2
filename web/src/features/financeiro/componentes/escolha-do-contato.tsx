import { useDeferredValue, useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useContatos } from "../api/criar-honorario";

export interface ContatoEscolhido {
  id: string;
  nome: string;
}

export function CampoDoForm(props: {
  id: string;
  rotulo: string;
  erro?: string;
  children: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-1">
      <Label htmlFor={props.id}>{props.rotulo}</Label>
      {props.children}
      {props.erro !== undefined && (
        <p role="alert" className="text-xs text-destructive">
          {props.erro}
        </p>
      )}
    </div>
  );
}

interface Props {
  contato: ContatoEscolhido | null;
  aoEscolher: (c: ContatoEscolhido | null) => void;
  erro?: string;
}

export function EscolhaDoContato({ contato, aoEscolher, erro }: Props) {
  const [texto, setTexto] = useState("");
  if (contato !== null)
    return (
      <div className="flex items-center justify-between gap-2 text-sm">
        <span>
          Contato: <strong>{contato.nome}</strong>
        </span>
        <Button variante="fantasma" onClick={() => aoEscolher(null)}>
          Trocar
        </Button>
      </div>
    );
  return (
    <CampoDoForm id="nh-contato" rotulo="Contato" erro={erro}>
      <Input
        id="nh-contato"
        type="search"
        placeholder="Nome do contato"
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
      />
      <Resultados texto={texto} aoEscolher={aoEscolher} />
    </CampoDoForm>
  );
}

function Resultados({ texto, aoEscolher }: { texto: string; aoEscolher: Props["aoEscolher"] }) {
  const busca = useDeferredValue(texto.trim());
  const contatos = useContatos(busca);
  const dica = "text-xs text-muted-foreground";
  if (busca.length < 2) return <p className={dica}>Digite ao menos 2 letras do nome.</p>;
  if (contatos.isPending) return <p className={dica}>Buscando...</p>;
  if (contatos.isError)
    return <p className="text-xs text-destructive">Não foi possível buscar contatos.</p>;
  if (contatos.data.length === 0) return <p className={dica}>Nenhum contato com esse nome.</p>;
  return (
    <ul className="flex flex-col">
      {contatos.data.map((c) => (
        <li key={c.id}>
          <Button
            variante="fantasma"
            className="w-full justify-start"
            onClick={() => aoEscolher({ id: c.id, nome: c.nome })}
          >
            {c.nome}
          </Button>
        </li>
      ))}
    </ul>
  );
}
