import { useState, type FormEvent, type ReactNode } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useConvidar, type Convite, type NovoConvite } from "../api/convites";
import { ROTULOS } from "../rotulos";

type Campo = "nome" | "email" | "geral";
type Erro = { campo: Campo; texto: string };

const PAPEIS = [
  "atendente",
  "gestor",
  "admin",
] as const satisfies readonly Convite["papel"][];

export function validarConvite(convite: NovoConvite): Erro | undefined {
  if (convite.nome === "") return { campo: "nome", texto: "Informe o nome" };
  if (!convite.email.includes("@"))
    return { campo: "email", texto: "Informe um email válido" };
  return undefined;
}

// 409, 422 e 429 trazem no title a frase pronta para a tela (spec 040, itens 7, 10 e 15)
function erroDoServidor(e: Error): Erro {
  if (
    e instanceof ErroDaApi &&
    e.titulo !== undefined &&
    [409, 422, 429].includes(e.status)
  ) {
    return { campo: e.status === 409 ? "email" : "geral", texto: e.titulo };
  }
  return {
    campo: "geral",
    texto: "Não foi possível convidar. Confira a conexão e tente de novo.",
  };
}

function lerFormulario(dados: FormData): NovoConvite {
  const papel = PAPEIS.find((p) => p === dados.get("papel")) ?? "atendente";
  return {
    nome: String(dados.get("nome") ?? "").trim(),
    email: String(dados.get("email") ?? "").trim(),
    papel,
  };
}

export function NovoColaborador({ aoFechar }: { aoFechar: () => void }) {
  const convidar = useConvidar();
  const [erro, setErro] = useState<Erro>();
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const convite = lerFormulario(new FormData(evento.currentTarget));
    const invalido = validarConvite(convite);
    setErro(invalido);
    if (invalido === undefined) {
      convidar.mutate(convite, { onError: (e) => setErro(erroDoServidor(e)) });
    }
  };
  const msg = (campo: Campo) =>
    erro?.campo === campo ? erro.texto : undefined;
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4">
      <div
        onKeyDown={(evento) => evento.key === "Escape" && aoFechar()}
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-novo-colaborador"
        className="max-h-full w-full max-w-md space-y-4 overflow-y-auto rounded-xl border bg-card p-5 shadow-lg"
      >
        {convidar.data === undefined ? (
          <Formulario
            aoEnviar={enviar}
            aoFechar={aoFechar}
            msg={msg}
            pendente={convidar.isPending}
          />
        ) : (
          <ConviteCriado convite={convidar.data} aoFechar={aoFechar} />
        )}
      </div>
    </div>
  );
}

interface FormularioProps {
  aoEnviar: (evento: FormEvent<HTMLFormElement>) => void;
  aoFechar: () => void;
  msg: (campo: Campo) => string | undefined;
  pendente: boolean;
}

function Formulario({ aoEnviar, aoFechar, msg, pendente }: FormularioProps) {
  return (
    <form noValidate onSubmit={aoEnviar} className="space-y-4">
      <h2 id="titulo-novo-colaborador" className="font-semibold">
        Novo colaborador
      </h2>
      <Campos msg={msg} />
      {msg("geral") !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {msg("geral")}
        </p>
      )}
      <div className="flex justify-end gap-2 pt-2">
        <Button variante="contorno" onClick={aoFechar}>
          Cancelar
        </Button>
        <Button type="submit" disabled={pendente}>
          {pendente ? "Convidando..." : "Convidar colaborador"}
        </Button>
      </div>
    </form>
  );
}

function Campos({ msg }: { msg: (campo: Campo) => string | undefined }) {
  return (
    <>
      <Rotulado rotulo="Nome" erro={msg("nome")}>
        <Input
          name="nome"
          autoFocus
          maxLength={120}
          aria-invalid={msg("nome") !== undefined}
        />
      </Rotulado>
      <Rotulado rotulo="Email" erro={msg("email")}>
        <Input
          name="email"
          type="email"
          maxLength={254}
          aria-invalid={msg("email") !== undefined}
        />
      </Rotulado>
      <Rotulado rotulo="Cargo">
        <select
          name="papel"
          defaultValue="atendente"
          className="h-9 w-full rounded-lg border border-input bg-card px-3 text-sm"
        >
          {PAPEIS.map((p) => (
            <option key={p} value={p}>
              {ROTULOS[p]}
            </option>
          ))}
        </select>
      </Rotulado>
    </>
  );
}

function Rotulado({
  rotulo,
  erro,
  children,
}: {
  rotulo: string;
  erro?: string;
  children: ReactNode;
}) {
  return (
    <div className="space-y-1.5">
      <label className="block space-y-1.5">
        <span className="text-xs text-muted-foreground">{rotulo}</span>
        {children}
      </label>
      {erro !== undefined && (
        <p role="alert" className="text-xs text-destructive">
          {erro}
        </p>
      )}
    </div>
  );
}

function ConviteCriado({
  convite,
  aoFechar,
}: {
  convite: Convite;
  aoFechar: () => void;
}) {
  return (
    <div className="space-y-4">
      <h2 id="titulo-novo-colaborador" className="font-semibold">
        {convite.link === undefined
          ? "Convite já enviado"
          : "Colaborador criado"}
      </h2>
      {convite.link === undefined ? (
        <p className="text-sm text-muted-foreground">
          {convite.email} já tem um convite valendo até{" "}
          {formatarData(convite.expiraEm)}. Use o link que você recebeu ao
          convidar; para um novo, espere esse vencer.
        </p>
      ) : (
        <LinkDoConvite link={`${window.location.origin}${convite.link}`} />
      )}
      <div className="flex justify-end">
        <Button onClick={aoFechar}>Fechar</Button>
      </div>
    </div>
  );
}

function LinkDoConvite({ link }: { link: string }) {
  const [copiado, setCopiado] = useState<"sim" | "falhou">();
  const copiar = () =>
    void navigator.clipboard.writeText(link).then(
      () => setCopiado("sim"),
      () => setCopiado("falhou"),
    );
  return (
    <div className="space-y-2">
      <div className="flex gap-2">
        <Input
          readOnly
          value={link}
          aria-label="Link do convite"
          className="font-mono text-xs"
        />
        <Button variante="contorno" onClick={copiar}>
          {copiado === "sim" ? "Link copiado" : "Copiar link"}
        </Button>
      </div>
      {copiado === "falhou" && (
        <p role="alert" className="text-xs text-destructive">
          Não deu para copiar. Selecione o link acima e copie.
        </p>
      )}
      <p className="text-sm text-muted-foreground">
        Passe este link para a pessoa. Ela cria a própria senha ao abrir; o link
        vale 72 horas.
      </p>
    </div>
  );
}

function formatarData(iso: string) {
  return new Date(iso).toLocaleString("pt-BR", {
    timeZone: "America/Sao_Paulo",
    dateStyle: "short",
    timeStyle: "short",
  });
}
