import { useRef, useState, type FormEvent, type KeyboardEvent } from "react";

import { Button } from "@/ui/button";

import { ANEXO_MAX, useEnviarAnexo } from "../api/anexos";
import { useEnviarTexto, type MensagemChat } from "../api/mensagens";
import { useAvisarDigitando } from "../api/presenca";
import { textoDoErro } from "../formatacao";
import { GravadorDeAudio } from "./gravador-de-audio";
import { IconeChat } from "./icones";
import { resumoDaMensagem } from "./bolha";
import { CartoesPendentes } from "./miniatura";
import { ListaDeMencao, idDaOpcao, useMencao } from "./lista-de-mencao";

// o mesmo envio repetido depois de falha leva o mesmo idCliente: o servidor não duplica
export function useIdCliente() {
  const pendente = useRef<{ chave: string; id: string }>(undefined);
  return {
    para: (chave: string) => {
      if (pendente.current?.chave !== chave)
        pendente.current = { chave, id: crypto.randomUUID() };
      return pendente.current.id;
    },
    limpar: () => (pendente.current = undefined),
  };
}

function useEscrever(
  id: string,
  resposta: MensagemChat | undefined,
  aoEnviado: () => void,
) {
  const [texto, setTexto] = useState("");
  const [aviso, setAviso] = useState<string>();
  const [pendente, setPendente] = useState<File>();
  const envioTexto = useEnviarTexto(id);
  const anexo = useEnviarAnexo(id);
  const avisar = useAvisarDigitando(id);
  const ids = useIdCliente();
  const respostaAId = resposta?.id;
  const ok = () => {
    ids.limpar();
    aoEnviado();
  };
  function mandar() {
    const limpo = texto.trim();
    if (pendente) return enviarArquivo(pendente, undefined, limpo);
    if (limpo === "" || envioTexto.isPending) return;
    const corpo = {
      texto: limpo,
      idCliente: ids.para(`t:${limpo}`),
      respostaAId,
    };
    envioTexto.mutate(corpo, { onSuccess: () => (ok(), setTexto("")) });
  }
  // arquivo escolhido fica no composer até o envio; áudio gravado vai direto
  function escolher(arquivo: File) {
    setAviso(undefined);
    if (arquivo.size > ANEXO_MAX) return setAviso("Arquivo maior que 25 MB.");
    setPendente(arquivo);
  }
  function enviarArquivo(arquivo: File, duracaoSegundos?: number, legenda?: string) {
    setAviso(undefined);
    if (arquivo.size > ANEXO_MAX) return setAviso("Arquivo maior que 25 MB.");
    if (anexo.isPending) return;
    const idCliente = ids.para(
      `a:${arquivo.name}:${arquivo.size}:${duracaoSegundos ?? ""}:${legenda ?? ""}`,
    );
    anexo.mutate(
      { arquivo, idCliente, respostaAId, duracaoSegundos, texto: legenda },
      {
        onSuccess: () => {
          ok();
          if (legenda !== undefined) (setPendente(undefined), setTexto(""));
        },
      },
    );
  }
  const anexar = (arquivo: File, duracaoSegundos: number) =>
    enviarArquivo(arquivo, duracaoSegundos);
  function aoTeclar(e: KeyboardEvent<HTMLTextAreaElement>) {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      mandar();
    }
  }
  function escrever(novo: string) {
    setTexto(novo);
    if (novo.trim() !== "") avisar();
  }
  const erro = envioTexto.error ?? anexo.error;
  return {
    texto,
    escrever,
    mandar,
    anexar,
    escolher,
    pendente,
    tirar: () => setPendente(undefined),
    aoTeclar,
    aviso,
    erro,
    envioTexto,
    anexo,
  };
}

function Falha(p: { aviso: string | undefined; erro: unknown }) {
  if (p.aviso === undefined && p.erro === null) return null;
  return (
    <p role="alert" className="mb-2 text-xs text-destructive">
      {p.aviso ??
        textoDoErro(p.erro, "A mensagem não foi enviada. Tente de novo.")}
    </p>
  );
}

function Resposta(p: { m: MensagemChat; aoCancelar: () => void }) {
  return (
    <div className="mb-2 flex items-center gap-2 border-l-2 pl-2 text-xs">
      <div className="min-w-0 flex-1">
        <p className="font-medium">
          Respondendo {p.m.autorNome ?? "Colaborador"}
        </p>
        <p className="truncate text-muted-foreground">
          {resumoDaMensagem(p.m)}
        </p>
      </div>
      <Button
        variante="fantasma"
        className="h-7 px-2 text-xs"
        onClick={p.aoCancelar}
      >
        Cancelar resposta
      </Button>
    </div>
  );
}

const ICONE =
  "grid size-8 place-items-center rounded-md text-muted-foreground hover:bg-pairar hover:text-foreground disabled:opacity-50";

export function Anexar(p: {
  ocupado: boolean;
  aoEscolher: (f: File) => void;
  compacto?: boolean;
  // com aoEscolherVarios o seletor aceita vários arquivos de uma vez
  aoEscolherVarios?: (fs: File[]) => void;
}) {
  const campo = useRef<HTMLInputElement>(null);
  return (
    <>
      <input
        ref={campo}
        type="file"
        aria-label="Arquivo para anexar"
        className="hidden"
        multiple={p.aoEscolherVarios !== undefined}
        onChange={(e) => {
          const fs = Array.from(e.target.files ?? []);
          if (p.aoEscolherVarios && fs.length > 0) p.aoEscolherVarios(fs);
          else if (fs[0]) p.aoEscolher(fs[0]);
          e.target.value = "";
        }}
      />
      {p.compacto ? (
        <button
          type="button"
          aria-label={p.ocupado ? "Enviando..." : "Anexar"}
          title="Anexar arquivo"
          className={ICONE}
          disabled={p.ocupado}
          onClick={() => campo.current?.click()}
        >
          <IconeChat nome="clipe" />
        </button>
      ) : (
        <Button
          variante="contorno"
          className="h-9 px-3 text-xs"
          disabled={p.ocupado}
          onClick={() => campo.current?.click()}
        >
          {p.ocupado ? "Enviando..." : "Anexar"}
        </Button>
      )}
    </>
  );
}

export function Composer(p: {
  id: string;
  euId?: string;
  resposta: MensagemChat | undefined;
  aoLimparResposta: () => void;
  plana?: boolean;
}) {
  const e = useEscrever(p.id, p.resposta, p.aoLimparResposta);
  const campo = useRef<HTMLTextAreaElement>(null);
  const m = useMencao(campo, e.texto, e.escrever, p.euId);
  const ativa = m.opcoes[m.indice];
  const enviar = (ev: FormEvent) => {
    ev.preventDefault();
    e.mandar();
  };
  // o "@" da barra põe a arroba no cursor e abre a mesma lista de menção
  const arroba = () => {
    const pos = campo.current?.selectionStart ?? e.texto.length;
    const antes = e.texto.slice(0, pos);
    const espaco = antes === "" || /\s$/.test(antes) ? "" : " ";
    const cursor = pos + espaco.length + 1;
    e.escrever(`${antes}${espaco}@${e.texto.slice(pos)}`);
    m.mover(cursor);
    requestAnimationFrame(() => {
      campo.current?.focus();
      campo.current?.setSelectionRange(cursor, cursor);
    });
  };
  const caixa = (
    <textarea
      ref={campo}
      aria-label="Mensagem"
      role="combobox"
      aria-autocomplete="list"
      aria-expanded={m.opcoes.length > 0}
      aria-controls={m.opcoes.length > 0 ? "lista-de-mencao" : undefined}
      aria-activedescendant={ativa ? idDaOpcao(ativa) : undefined}
      rows={p.plana ? 2 : 1}
      maxLength={4000}
      value={e.texto}
      onChange={(ev) => {
        e.escrever(ev.target.value);
        m.mover(ev.target.selectionStart);
      }}
      onSelect={(ev) => m.mover(ev.currentTarget.selectionStart)}
      onKeyDown={(ev) => {
        if (!m.teclar(ev)) e.aoTeclar(ev);
      }}
      placeholder={
        p.plana
          ? "Escreva um comentário"
          : "Escreva uma mensagem... (@ marca alguém)"
      }
      className={
        p.plana
          ? "block max-h-40 min-h-12 w-full resize-none bg-transparent px-3 pt-2.5 text-sm placeholder:text-muted-foreground focus-visible:outline-none"
          : "max-h-32 min-h-9 flex-1 resize-none rounded-md border bg-background px-3 py-2 text-sm"
      }
    />
  );
  const vazio =
    (e.texto.trim() === "" && !e.pendente) || e.envioTexto.isPending || e.anexo.isPending;
  const cartoes = (
    <CartoesPendentes
      arquivos={e.pendente ? [e.pendente] : []}
      aoRemover={e.anexo.isPending ? undefined : e.tirar}
    />
  );
  if (p.plana) {
    return (
      <form onSubmit={enviar} className="shrink-0 p-3">
        {p.resposta && (
          <Resposta m={p.resposta} aoCancelar={p.aoLimparResposta} />
        )}
        <Falha aviso={e.aviso} erro={e.erro} />
        <div className="rounded-xl border bg-card focus-within:border-ring">
          {cartoes}
          <div className="relative">
            <ListaDeMencao
              opcoes={m.opcoes}
              indice={m.indice}
              aoEscolher={m.escolher}
            />
            {caixa}
          </div>
          <div className="flex flex-wrap items-center gap-0.5 px-1.5 pb-1.5">
            <Anexar
              compacto
              ocupado={e.anexo.isPending}
              aoEscolher={e.escolher}
            />
            <button
              type="button"
              aria-label="Marcar alguém"
              title="Marcar alguém (@)"
              className={ICONE}
              onClick={arroba}
            >
              <IconeChat nome="arroba" />
            </button>
            <GravadorDeAudio
              compacto
              desligado={e.anexo.isPending}
              aoGravar={(f, s) => e.anexar(f, s)}
            />
            <button
              type="submit"
              aria-label="Enviar mensagem"
              title="Enviar (Enter)"
              disabled={vazio}
              className="ml-auto grid size-8 place-items-center rounded-md bg-primary text-primary-foreground hover:opacity-90 disabled:bg-muted disabled:text-muted-foreground"
            >
              <IconeChat nome="enviar" />
            </button>
          </div>
        </div>
      </form>
    );
  }
  return (
    <form onSubmit={enviar} className="border-t p-3">
      {p.resposta && (
        <Resposta m={p.resposta} aoCancelar={p.aoLimparResposta} />
      )}
      <Falha aviso={e.aviso} erro={e.erro} />
      {e.pendente && <div className="mb-2 -ml-2">{cartoes}</div>}
      <div className="flex items-end gap-2">
        <Anexar ocupado={e.anexo.isPending} aoEscolher={e.escolher} />
        <div className="relative flex flex-1">
          <ListaDeMencao
            opcoes={m.opcoes}
            indice={m.indice}
            aoEscolher={m.escolher}
          />
          {caixa}
        </div>
        <GravadorDeAudio
          desligado={e.anexo.isPending}
          aoGravar={(f, s) => e.anexar(f, s)}
        />
        <Button type="submit" className="h-9" disabled={vazio}>
          Enviar mensagem
        </Button>
      </div>
    </form>
  );
}
