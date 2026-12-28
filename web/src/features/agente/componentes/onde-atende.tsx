import { useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useDefinirNumeros, useNumerosWhatsapp, type NumerosDoAgente } from "../api/cadastro";
import { mensagemDoErro } from "../formatacao";

const TODOS: NumerosDoAgente = { todos: true, numeros: [], instagram: true };

interface Props {
  id: string;
  // ausente = sem restrição (spec 029, cenário 7)
  salvos: NumerosDoAgente | undefined;
  admin: boolean;
}

export function OndeAtende({ id, salvos = TODOS, admin }: Props) {
  const numeros = useNumerosWhatsapp();
  return (
    <section aria-labelledby="onde-atende" className="space-y-3">
      <div className="space-y-1">
        <h2 id="onde-atende" className="text-base font-semibold">
          Onde atende
        </h2>
        <p className="text-sm text-muted-foreground">
          A mensagem só chega a este agente pelos números escolhidos aqui.
        </p>
      </div>
      <AvisoDeFalha consulta={numeros} />
      {numeros.isPending ? (
        <Carregando rotulo="Lendo os números">
          <Esqueleto className="h-20 w-full" />
        </Carregando>
      ) : numeros.isLoadingError ? (
        <EstadoErro
          mensagem="Não foi possível ler os números do WhatsApp."
          aoTentar={() => void numeros.refetch()}
        />
      ) : (
        <Escolha
          key={JSON.stringify(salvos)}
          id={id}
          salvos={salvos}
          numeros={numeros.data}
          admin={admin}
        />
      )}
    </section>
  );
}

interface PropsDaEscolha {
  id: string;
  salvos: NumerosDoAgente;
  numeros: { id: string; numeroExibido: string }[];
  admin: boolean;
}

function useEscolha(id: string, salvos: NumerosDoAgente) {
  const [escolha, setEscolha] = useState(salvos);
  const definir = useDefinirNumeros(id);
  const mudou = JSON.stringify(escolha) !== JSON.stringify(salvos);
  const alternar = (numero: string) =>
    setEscolha({
      ...escolha,
      numeros: escolha.numeros.includes(numero)
        ? escolha.numeros.filter((n) => n !== numero)
        : [...escolha.numeros, numero],
    });
  return { escolha, setEscolha, definir, mudou, alternar };
}

function Escolha({ id, salvos, numeros, admin }: PropsDaEscolha) {
  const { escolha, setEscolha, definir, mudou, alternar } = useEscolha(id, salvos);
  return (
    <div className="space-y-3">
      <ModoDeAtender
        todos={escolha.todos}
        admin={admin}
        aoMudar={(todos) => setEscolha({ ...escolha, todos })}
      />
      {!escolha.todos && (
        <Canais
          escolha={escolha}
          numeros={numeros}
          admin={admin}
          aoAlternar={alternar}
          aoAlternarInstagram={() => setEscolha({ ...escolha, instagram: !escolha.instagram })}
        />
      )}
      {definir.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(definir.error, { padrao: "Não foi possível salvar. Tente de novo." })}
        </p>
      )}
      {admin && (
        <Button disabled={!mudou || definir.isPending} onClick={() => definir.mutate(escolha)}>
          {definir.isPending ? "Salvando…" : "Salvar onde atende"}
        </Button>
      )}
    </div>
  );
}

interface PropsDosCanais {
  escolha: NumerosDoAgente;
  numeros: { id: string; numeroExibido: string }[];
  admin: boolean;
  aoAlternar: (numero: string) => void;
  aoAlternarInstagram: () => void;
}

function Canais({ escolha, numeros, admin, aoAlternar, aoAlternarInstagram }: PropsDosCanais) {
  return (
    <>
      <ul aria-label="Onde atende" className="divide-y border-y">
        {numeros.map((n) => (
          <Opcao
            key={n.id}
            rotulo={n.numeroExibido}
            marcado={escolha.numeros.includes(n.id)}
            admin={admin}
            aoTrocar={() => aoAlternar(n.id)}
          />
        ))}
        <Opcao
          rotulo="Instagram"
          marcado={escolha.instagram}
          admin={admin}
          aoTrocar={aoAlternarInstagram}
        />
      </ul>
      {escolha.numeros.length === 0 && !escolha.instagram && (
        <p className="text-sm text-muted-foreground">
          Sem número nem Instagram, ele não recebe mensagens.
        </p>
      )}
    </>
  );
}

interface PropsDoModo {
  todos: boolean;
  admin: boolean;
  aoMudar: (todos: boolean) => void;
}

function ModoDeAtender({ todos, admin, aoMudar }: PropsDoModo) {
  const opcoes = [
    { valor: true, rotulo: "Todos os números e o Instagram" },
    { valor: false, rotulo: "Só onde eu escolher" },
  ];
  return (
    <fieldset className="flex flex-wrap gap-x-4 gap-y-1">
      <legend className="sr-only">Onde o agente atende</legend>
      {opcoes.map(({ valor, rotulo }) => (
        <label key={rotulo} className="flex items-center gap-2 text-sm">
          <input
            type="radio"
            name="onde-atende"
            disabled={!admin}
            checked={todos === valor}
            onChange={() => aoMudar(valor)}
          />
          {rotulo}
        </label>
      ))}
    </fieldset>
  );
}

interface PropsDaOpcao {
  rotulo: string;
  marcado: boolean;
  admin: boolean;
  aoTrocar: () => void;
}

function Opcao({ rotulo, marcado, admin, aoTrocar }: PropsDaOpcao) {
  return (
    <li className="py-2">
      <label className="flex items-center gap-3 text-sm tabular-nums">
        <input type="checkbox" disabled={!admin} checked={marcado} onChange={aoTrocar} />
        {rotulo}
      </label>
    </li>
  );
}
