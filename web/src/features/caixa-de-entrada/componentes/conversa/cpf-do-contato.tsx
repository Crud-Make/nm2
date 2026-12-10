import { useId, useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import type { ConversaResumo } from "@/api/tipos";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useDefinirCpf } from "../../api/cpf";
import { CPF_MAX, cpfMascarado, cpfValido } from "../../regras/cpf";

const LINK =
  "font-medium text-canal-acento-texto underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

// o cliente confirma o CPF antes de saber do processo (spec 026, cenários 11-14); a tela só mostra o final
export function CpfDoContato({ conversa }: { conversa: ConversaResumo }) {
  const [editando, setEditando] = useState(false);
  const final = conversa.contato.cpfFinal;
  if (editando)
    return (
      <CampoDoCpf conversa={conversa} aoFechar={() => setEditando(false)} />
    );
  return (
    <p className="flex items-center gap-2 px-3 pb-2 text-xs md:px-5">
      <span className="text-muted-foreground">CPF</span>
      <span className="tabular-nums">
        {final === undefined ? "sem cadastro" : cpfMascarado(final)}
      </span>
      <button type="button" onClick={() => setEditando(true)} className={LINK}>
        {final === undefined ? "Cadastrar CPF" : "Trocar CPF"}
      </button>
    </p>
  );
}

function mensagemDoErro(erro: Error): string {
  if (ehStatus(erro, 400))
    return "O servidor recusou este CPF. Confira os 11 dígitos.";
  if (ehStatus(erro, 404))
    return "Contato não encontrado. Recarregue a conversa.";
  return "Não foi possível gravar o CPF. Tente de novo.";
}

interface CampoProps {
  conversa: ConversaResumo;
  aoFechar: () => void;
}

// o CPF digitado vive só aqui, até gravar ou fechar
function useCampoDoCpf({ conversa, aoFechar }: CampoProps) {
  const [cpf, setCpf] = useState("");
  const [invalido, setInvalido] = useState(false);
  const gravar = useDefinirCpf(conversa.id, conversa.contato.id, () => cpf);
  function enviar(evento: FormEvent) {
    evento.preventDefault();
    if (cpfValido(cpf)) gravar.mutate(undefined, { onSuccess: aoFechar });
    else setInvalido(true);
  }
  function mudar(valor: string) {
    setCpf(valor);
    setInvalido(false);
    gravar.reset();
  }
  const erro = invalido
    ? "CPF inválido. Confira os 11 dígitos."
    : gravar.isError
      ? mensagemDoErro(gravar.error)
      : undefined;
  return { cpf, mudar, enviar, erro, gravando: gravar.isPending };
}

function CampoDoCpf(props: CampoProps) {
  const { cpf, mudar, enviar, erro, gravando } = useCampoDoCpf(props);
  const idDoErro = useId();
  return (
    <form
      onSubmit={enviar}
      className="flex flex-wrap items-center gap-2 px-3 pb-2 md:px-5"
    >
      <Input
        autoFocus
        aria-label="CPF do contato"
        placeholder="000.000.000-00"
        inputMode="numeric"
        autoComplete="off"
        maxLength={CPF_MAX}
        className="h-8 w-44 tabular-nums"
        aria-invalid={erro !== undefined}
        aria-describedby={erro === undefined ? undefined : idDoErro}
        value={cpf}
        onChange={(e) => mudar(e.target.value)}
      />
      <Button type="submit" className="h-8 px-3" disabled={gravando}>
        {gravando ? "Gravando…" : "Gravar CPF"}
      </Button>
      <Button variante="fantasma" className="h-8 px-3" onClick={props.aoFechar}>
        Cancelar
      </Button>
      {erro !== undefined && (
        <p
          id={idDoErro}
          role="alert"
          className="basis-full text-xs text-destructive"
        >
          {erro}
        </p>
      )}
    </form>
  );
}
