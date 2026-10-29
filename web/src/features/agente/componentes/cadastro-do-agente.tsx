import { useId, useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import type { AgenteNovo } from "../api/cadastro";
import {
  ASSUNTO_MAX,
  contarCaracteres,
  EXEMPLO_MAX,
  EXEMPLOS_MAX,
  EXEMPLOS_MIN,
  NOME_MAX,
} from "../formatacao";

const VAZIO: AgenteNovo = { nome: "", assunto: "", exemplos: ["", "", ""] };

// a régua do contrato (AgenteNovo), contada como o servidor: aparado, em caracteres
function oQueFalta({ nome, assunto, exemplos }: AgenteNovo): string | undefined {
  const tamanho = (texto: string) => contarCaracteres(texto.trim());
  if (tamanho(nome) === 0) return "Dê um nome ao agente.";
  if (tamanho(nome) > NOME_MAX) return `O nome vai até ${NOME_MAX} caracteres.`;
  if (tamanho(assunto) === 0) return "Diga do que ele trata.";
  if (tamanho(assunto) > ASSUNTO_MAX) return `Do que ele trata vai até ${ASSUNTO_MAX} caracteres.`;
  if (exemplos.some((e) => tamanho(e) === 0)) return "Preencha ou remova o exemplo vazio.";
  if (exemplos.some((e) => tamanho(e) > EXEMPLO_MAX))
    return `Cada exemplo vai até ${EXEMPLO_MAX} caracteres.`;
  return undefined;
}

const aparado = ({ nome, assunto, exemplos }: AgenteNovo): AgenteNovo => ({
  nome: nome.trim(),
  assunto: assunto.trim(),
  exemplos: exemplos.map((e) => e.trim()),
});

interface Props {
  inicial?: AgenteNovo;
  rotulo: string;
  salvando: boolean;
  // o 409 (nome repetido, limite de 20) e o 400 já em texto da tela
  erro: string | undefined;
  aoSalvar: (cadastro: AgenteNovo) => void;
  aoCancelar: () => void;
}

// nome, do que ele trata e de 3 a 10 exemplos de mensagens de cliente (spec 029, cenário 1)
export function CadastroDoAgente({ inicial = VAZIO, rotulo, salvando, erro, ...acoes }: Props) {
  const [cadastro, setCadastro] = useState(inicial);
  const falta = oQueFalta(cadastro);
  const mudar = (parte: Partial<AgenteNovo>) => setCadastro({ ...cadastro, ...parte });
  function enviar(evento: FormEvent) {
    evento.preventDefault();
    if (falta === undefined) acoes.aoSalvar(aparado(cadastro));
  }
  return (
    <form aria-label={rotulo} className="space-y-4" onSubmit={enviar}>
      <Campo
        rotulo="Nome"
        max={NOME_MAX}
        valor={cadastro.nome}
        aoMudar={(nome) => mudar({ nome })}
      />
      <Campo
        rotulo="Do que ele trata"
        max={ASSUNTO_MAX}
        valor={cadastro.assunto}
        aoMudar={(assunto) => mudar({ assunto })}
      />
      <Exemplos exemplos={cadastro.exemplos} aoMudar={(exemplos) => mudar({ exemplos })} />
      <div className="flex flex-wrap items-center gap-2">
        <Button
          type="submit"
          // desligado sem o azul, como o Publicar: não pode parecer clicável
          className="disabled:bg-muted disabled:text-muted-foreground disabled:opacity-100"
          disabled={falta !== undefined || salvando}
        >
          {salvando ? "Salvando…" : rotulo}
        </Button>
        <Button variante="fantasma" onClick={acoes.aoCancelar}>
          Cancelar
        </Button>
      </div>
      <Aviso erro={erro} falta={falta} />
    </form>
  );
}

// o erro do servidor vence; sem ele, o que ainda falta preencher
function Aviso({ erro, falta }: { erro: string | undefined; falta: string | undefined }) {
  if (erro !== undefined) {
    return (
      <p role="alert" className="text-sm text-destructive">
        {erro}
      </p>
    );
  }
  return falta === undefined ? null : <p className="text-sm text-muted-foreground">{falta}</p>;
}

interface PropsDoCampo {
  rotulo: string;
  max: number;
  valor: string;
  aoMudar: (valor: string) => void;
}

function Campo({ rotulo, max, valor, aoMudar }: PropsDoCampo) {
  const id = useId();
  const tamanho = contarCaracteres(valor.trim());
  return (
    <div className="space-y-1.5">
      <div className="flex items-baseline justify-between gap-3">
        <Label htmlFor={id}>{rotulo}</Label>
        <span className="text-xs text-muted-foreground tabular-nums">
          {tamanho} / {max}
        </span>
      </div>
      <Input
        id={id}
        value={valor}
        aria-invalid={tamanho > max}
        onChange={(evento) => aoMudar(evento.target.value)}
      />
    </div>
  );
}

interface PropsDosExemplos {
  exemplos: string[];
  aoMudar: (exemplos: string[]) => void;
}

function Exemplos({ exemplos, aoMudar }: PropsDosExemplos) {
  const trocar = (i: number, texto: string) =>
    aoMudar(exemplos.map((e, j) => (j === i ? texto : e)));
  return (
    <fieldset className="space-y-2">
      <legend className="text-sm font-medium">Mensagens de cliente que são dele</legend>
      <p className="text-xs text-muted-foreground">
        De {EXEMPLOS_MIN} a {EXEMPLOS_MAX}, como o cliente escreveria. Servem para a mensagem chegar
        ao agente certo.
      </p>
      <ol className="space-y-2">
        {exemplos.map((exemplo, i) => (
          // a posição é a identidade: o texto muda a cada tecla
          <li key={i} className="flex items-center gap-2">
            <Input
              aria-label={`Exemplo ${i + 1}`}
              value={exemplo}
              aria-invalid={contarCaracteres(exemplo.trim()) > EXEMPLO_MAX}
              onChange={(evento) => trocar(i, evento.target.value)}
            />
            {exemplos.length > EXEMPLOS_MIN && (
              <Button
                variante="fantasma"
                aria-label={`Remover exemplo ${i + 1}`}
                onClick={() => aoMudar(exemplos.filter((_, j) => j !== i))}
              >
                Remover
              </Button>
            )}
          </li>
        ))}
      </ol>
      {exemplos.length < EXEMPLOS_MAX && (
        <Button variante="contorno" className="h-8" onClick={() => aoMudar([...exemplos, ""])}>
          Acrescentar exemplo
        </Button>
      )}
    </fieldset>
  );
}
