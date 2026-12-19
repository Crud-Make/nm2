import { cn } from "cn";
import { useId, useState } from "react";

import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import {
  mensagemDeGravacao,
  useEditarPasta,
  type EdicaoDaPasta,
  type Pasta,
} from "../api/pasta";

export type CampoDeTexto = Exclude<
  keyof EdicaoDaPasta,
  "area" | "status" | "urgencia" | "advogadoId" | "estagiarioId" | "cor" | "grupoId"
>;

interface Props {
  pasta: Pasta;
  campo: CampoDeTexto;
  rotulo: string;
  tipo?: "text" | "date" | "email" | "tel";
  classe?: string;
  // o título da demanda: rótulo só para leitor de tela, texto grande, nome do cliente em cinza
  titulo?: boolean;
  // a descrição da pasta: área grande sem caixa, "Adicione uma descrição" (spec 074, cenário 4)
  descricao?: boolean;
}

function corpoDe(campo: CampoDeTexto, texto: string): EdicaoDaPasta {
  const corpo: EdicaoDaPasta = {};
  if (campo === "nome") corpo.nome = texto;
  else corpo[campo] = texto === "" ? null : texto;
  return corpo;
}

export function useGravacao(pasta: Pasta, campo: CampoDeTexto) {
  const salvo = pasta[campo] ?? "";
  const [texto, setTexto] = useState(salvo);
  const [aviso, setAviso] = useState<string>();
  const editar = useEditarPasta();
  const gravar = () => {
    const limpo = texto.trim();
    if (limpo === salvo) return setAviso(undefined);
    if (campo === "nome" && limpo === "")
      return setAviso("O nome não pode ficar vazio");
    editar.mutate(
      { id: pasta.id, campos: corpoDe(campo, limpo) },
      {
        onSuccess: () => setAviso(undefined),
        onError: (e) => setAviso(mensagemDeGravacao(e)),
      },
    );
  };
  return { texto, setTexto, aviso, gravar, salvo };
}

// grava ao sair do campo, sem botão de salvar; se falhar, o texto fica e o aviso aparece embaixo
// (cenário 16, falhas 41 e 44)
export function CampoQueGrava({
  pasta,
  campo,
  rotulo,
  tipo = "text",
  classe,
  titulo = false,
  descricao = false,
}: Props) {
  const { texto, setTexto, aviso, gravar } = useGravacao(pasta, campo);
  const id = useId();
  if (descricao) {
    return (
      <div className={cn("space-y-1", classe)}>
        <Label htmlFor={id} className="sr-only">
          {rotulo}
        </Label>
        <textarea
          id={id}
          rows={4}
          value={texto}
          onChange={(e) => setTexto(e.target.value)}
          onBlur={gravar}
          placeholder="Adicione uma descrição"
          aria-invalid={aviso !== undefined}
          className="block min-h-24 w-full resize-y rounded-md border border-transparent bg-transparent px-1 py-1 text-sm placeholder:text-muted-foreground hover:border-input focus-visible:border-input focus-visible:outline-none"
        />
        {aviso !== undefined && (
          <p role="alert" className="text-xs text-destructive">
            {aviso}
          </p>
        )}
      </div>
    );
  }
  return (
    <div className={cn("space-y-1", classe)}>
      <Label
        htmlFor={id}
        className={titulo ? "sr-only" : "text-xs text-muted-foreground"}
      >
        {rotulo}
      </Label>
      <Input
        id={id}
        type={tipo}
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
        onBlur={gravar}
        aria-invalid={aviso !== undefined}
        aria-describedby={aviso === undefined ? undefined : `${id}-aviso`}
        placeholder={titulo ? pasta.nome : undefined}
        className={
          titulo
            ? "h-12 border-transparent bg-transparent px-1 text-2xl font-semibold shadow-none hover:border-border focus-visible:border-border focus-visible:ring-0"
            : "h-9"
        }
      />
      {aviso !== undefined && (
        <p id={`${id}-aviso`} role="alert" className="text-xs text-destructive">
          {aviso}
        </p>
      )}
    </div>
  );
}
