import { useRef, useState, type FormEvent, type KeyboardEvent } from "react";

import { Button } from "@/ui/button";

import { ANEXO_MAX, useEnviarAnexo } from "../api/anexos";
import { useEnviarTexto, type MensagemChat } from "../api/mensagens";
import { useAvisarDigitando } from "../api/presenca";
import { textoDoErro } from "../formatacao";
import { GravadorDeAudio } from "./gravador-de-audio";
import { resumoDaMensagem } from "./bolha";
import { ListaDeMencao, idDaOpcao, useMencao } from "./lista-de-mencao";

// o mesmo envio repetido depois de falha leva o mesmo idCliente: o servidor não duplica
export function useIdCliente() {
  const pendente = useRef<{ chave: string; id: string }>(undefined);
  return {
    para: (chave: string) => {
      if (pendente.current?.chave !== chave) pendente.current = { chave, id: crypto.randomUUID() };
      return pendente.current.id;
    },
    limpar: () => (pendente.current = undefined),
  };
}

function useEscrever(id: string, resposta: MensagemChat | undefined, aoEnviado: () => void) {
  const [texto, setTexto] = useState("");
  const [aviso, setAviso] = useState<string>();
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
    if (limpo === "" || envioTexto.isPending) return;
    const corpo = { texto: limpo, idCliente: ids.para(`t:${limpo}`), respostaAId };
    envioTexto.mutate(corpo, { onSuccess: () => (ok(), setTexto("")) });
  }
  function anexar(arquivo: File, duracaoSegundos?: number) {
    setAviso(undefined);
    if (arquivo.size > ANEXO_MAX) return setAviso("Arquivo maior que 25 MB.");
    const idCliente = ids.para(`a:${arquivo.name}:${arquivo.size}:${duracaoSegundos ?? ""}`);
    anexo.mutate({ arquivo, idCliente, respostaAId, duracaoSegundos }, { onSuccess: ok });
  }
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
  return { texto, escrever, mandar, anexar, aoTeclar, aviso, erro, envioTexto, anexo };
}

function Falha(p: { aviso: string | undefined; erro: unknown }) {
  if (p.aviso === undefined && p.erro === null) return null;
  return (
    <p role="alert" className="mb-2 text-xs text-destructive">
      {p.aviso ?? textoDoErro(p.erro, "A mensagem não foi enviada. Tente de novo.")}
    </p>
  );
}

function Resposta(p: { m: MensagemChat; aoCancelar: () => void }) {
  return (
    <div className="mb-2 flex items-center gap-2 border-l-2 pl-2 text-xs">
      <div className="min-w-0 flex-1">
        <p className="font-medium">Respondendo {p.m.autorNome ?? "Colaborador"}</p>
        <p className="truncate text-muted-foreground">{resumoDaMensagem(p.m)}</p>
      </div>
      <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={p.aoCancelar}>
        Cancelar resposta
      </Button>
    </div>
  );
}

function Anexar(p: { ocupado: boolean; aoEscolher: (f: File) => void }) {
  const campo = useRef<HTMLInputElement>(null);
  return (
    <>
      <input
        ref={campo}
        type="file"
        aria-label="Arquivo para anexar"
        className="hidden"
        onChange={(e) => {
          const f = e.target.files?.[0];
          if (f) p.aoEscolher(f);
          e.target.value = "";
        }}
      />
      <Button
        variante="contorno"
        className="h-9 px-3 text-xs"
        disabled={p.ocupado}
        onClick={() => campo.current?.click()}
      >
        {p.ocupado ? "Enviando..." : "Anexar"}
      </Button>
    </>
  );
}

export function Composer(p: {
  id: string;
  euId?: string;
  resposta: MensagemChat | undefined;
  aoLimparResposta: () => void;
}) {
  const e = useEscrever(p.id, p.resposta, p.aoLimparResposta);
  const campo = useRef<HTMLTextAreaElement>(null);
  const m = useMencao(campo, e.texto, e.escrever, p.euId);
  const ativa = m.opcoes[m.indice];
  const enviar = (ev: FormEvent) => {
    ev.preventDefault();
    e.mandar();
  };
  return (
    <form onSubmit={enviar} className="border-t p-3">
      {p.resposta && <Resposta m={p.resposta} aoCancelar={p.aoLimparResposta} />}
      <Falha aviso={e.aviso} erro={e.erro} />
      <div className="flex items-end gap-2">
        <Anexar ocupado={e.anexo.isPending} aoEscolher={(f) => e.anexar(f)} />
        <div className="relative flex flex-1">
          <ListaDeMencao opcoes={m.opcoes} indice={m.indice} aoEscolher={m.escolher} />
          <textarea
            ref={campo}
            aria-label="Mensagem"
            role="combobox"
            aria-autocomplete="list"
            aria-expanded={m.opcoes.length > 0}
            aria-controls={m.opcoes.length > 0 ? "lista-de-mencao" : undefined}
            aria-activedescendant={ativa ? idDaOpcao(ativa) : undefined}
            rows={1}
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
            placeholder="Escreva uma mensagem... (@ marca alguém)"
            className="max-h-32 min-h-9 flex-1 resize-none rounded-md border bg-background px-3 py-2 text-sm"
          />
        </div>
        <GravadorDeAudio desligado={e.anexo.isPending} aoGravar={(f, s) => e.anexar(f, s)} />
        <Button
          type="submit"
          className="h-9"
          disabled={e.texto.trim() === "" || e.envioTexto.isPending}
        >
          Enviar mensagem
        </Button>
      </div>
    </form>
  );
}
