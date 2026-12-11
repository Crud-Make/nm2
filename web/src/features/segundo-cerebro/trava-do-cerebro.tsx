import { useId, useState, type FormEvent, type ReactNode } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import {
  useCerebro,
  useDefinirSenha,
  useDestravar,
  useTrocarSenha,
  type EstadoCerebro,
} from "./api";

function mensagem(erro: unknown): string {
  if (erro instanceof ErroDaApi) {
    if (erro.status === 429) return "Muitas tentativas. Espere alguns minutos.";
    if (erro.titulo) return erro.titulo;
  }
  return "Não foi possível concluir. Tente de novo.";
}

// senha do segundo cérebro (spec 065): travado, pede a senha; livre, mostra o conteúdo e o ajuste da senha
export function TravaDoCerebro({ children }: { children: ReactNode }) {
  const consulta = useCerebro();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Conferindo a senha do segundo cérebro">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível conferir a senha do segundo cérebro."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const estado = consulta.data;
  if (estado.definida && estado.destravadoAte === undefined) {
    return <PedirSenha souDono={estado.souDono} />;
  }
  return (
    <div className="space-y-4">
      <AjusteDaSenha estado={estado} />
      {children}
    </div>
  );
}

function PedirSenha({ souDono }: { souDono: boolean }) {
  const id = useId();
  const [senha, setSenha] = useState("");
  const destravar = useDestravar();
  if (!souDono) {
    return (
      <p className="rounded-lg border p-4 text-sm text-muted-foreground">
        Segundo cérebro travado. Só quem definiu a senha pode abrir.
      </p>
    );
  }
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    destravar.mutate(senha);
  };
  return (
    <form
      onSubmit={enviar}
      className="max-w-sm space-y-2 rounded-lg border p-4"
    >
      <label htmlFor={id} className="text-sm font-medium">
        Segundo cérebro travado: digite a senha para abrir por 30 minutos
      </label>
      <Input
        id={id}
        type="password"
        autoComplete="current-password"
        value={senha}
        onChange={(e) => setSenha(e.target.value)}
        aria-invalid={destravar.isError || undefined}
      />
      {destravar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagem(destravar.error)}
        </p>
      )}
      <Button type="submit" disabled={senha === "" || destravar.isPending}>
        Abrir
      </Button>
    </form>
  );
}

function AjusteDaSenha({ estado }: { estado: EstadoCerebro }) {
  if (estado.definida && !estado.souDono) return null;
  return (
    <details className="rounded-lg border p-3 text-sm">
      <summary className="cursor-pointer font-medium">
        {estado.definida
          ? "Trocar a senha do segundo cérebro"
          : "Proteger o segundo cérebro com senha"}
      </summary>
      <div className="mt-3 max-w-sm">
        {estado.definida ? <TrocarSenha /> : <DefinirSenha />}
      </div>
    </details>
  );
}

function DefinirSenha() {
  const id = useId();
  const [senha, setSenha] = useState("");
  const definir = useDefinirSenha();
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        definir.mutate(senha);
      }}
      className="space-y-2"
    >
      <p className="text-muted-foreground">
        Só você terá a senha. Sem ela, ninguém vê nem muda o manual, o ensino e
        a base de conhecimento; o atendimento continua normal.
      </p>
      <label htmlFor={id} className="font-medium">
        Senha nova (8 a 128 caracteres)
      </label>
      <Input
        id={id}
        type="password"
        autoComplete="new-password"
        value={senha}
        onChange={(e) => setSenha(e.target.value)}
      />
      {definir.isError && (
        <p role="alert" className="text-destructive">
          {mensagem(definir.error)}
        </p>
      )}
      <Button type="submit" disabled={senha.length < 8 || definir.isPending}>
        Definir senha
      </Button>
    </form>
  );
}

function TrocarSenha() {
  const idAtual = useId();
  const idNova = useId();
  const [senhaAtual, setAtual] = useState("");
  const [senhaNova, setNova] = useState("");
  const trocar = useTrocarSenha();
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        trocar.mutate(
          { senhaAtual, senhaNova },
          { onSuccess: () => (setAtual(""), setNova("")) },
        );
      }}
      className="space-y-2"
    >
      <label htmlFor={idAtual} className="font-medium">
        Senha atual
      </label>
      <Input
        id={idAtual}
        type="password"
        autoComplete="current-password"
        value={senhaAtual}
        onChange={(e) => setAtual(e.target.value)}
      />
      <label htmlFor={idNova} className="font-medium">
        Senha nova
      </label>
      <Input
        id={idNova}
        type="password"
        autoComplete="new-password"
        value={senhaNova}
        onChange={(e) => setNova(e.target.value)}
      />
      {trocar.isError && (
        <p role="alert" className="text-destructive">
          {mensagem(trocar.error)}
        </p>
      )}
      {trocar.isSuccess && <p role="status">Senha trocada.</p>}
      <Button
        type="submit"
        disabled={senhaAtual === "" || senhaNova.length < 8 || trocar.isPending}
      >
        Trocar senha
      </Button>
    </form>
  );
}
