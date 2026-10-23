# Índice de front

Gerado por `scripts/gera-indice-referencia.py`; não editar à mão. Procure o tema aqui (`grep -i`) e leia só a linha apontada.


## openapi-fetch/api.md

- API — `front/openapi-fetch/api.md:8`
  - createClient — `front/openapi-fetch/api.md:10`
  - Fetch options — `front/openapi-fetch/api.md:27`
  - wrapAsPathBasedClient — `front/openapi-fetch/api.md:48`
  - querySerializer — `front/openapi-fetch/api.md:85`
    - Object syntax — `front/openapi-fetch/api.md:89`
      - Array styles — `front/openapi-fetch/api.md:114`
      - Object styles — `front/openapi-fetch/api.md:125`
    - Alternate function syntax — `front/openapi-fetch/api.md:139`
  - bodySerializer — `front/openapi-fetch/api.md:168`
    - URL-encoded body — `front/openapi-fetch/api.md:199`
  - pathSerializer — `front/openapi-fetch/api.md:215`
    - Custom Path Serializer — `front/openapi-fetch/api.md:219`
    - Default Path Serializer — `front/openapi-fetch/api.md:241`
  - Middleware — `front/openapi-fetch/api.md:254`
    - API — `front/openapi-fetch/api.md:285`
      - Parameters — `front/openapi-fetch/api.md:287`
      - Response — `front/openapi-fetch/api.md:311`
    - Ejecting middleware — `front/openapi-fetch/api.md:319`

## openapi-fetch/index.md

  - Setup — `front/openapi-fetch/index.md:63`
  - Basic usage — `front/openapi-fetch/index.md:104`
    - Pathname — `front/openapi-fetch/index.md:140`
    - Request — `front/openapi-fetch/index.md:155`
    - Response — `front/openapi-fetch/index.md:161`
    - Path-property style — `front/openapi-fetch/index.md:175`
  - Support — `front/openapi-fetch/index.md:196`

## openapi-fetch/middleware-auth.md

- Middleware & Auth — `front/openapi-fetch/middleware-auth.md:7`
  - Middleware — `front/openapi-fetch/middleware-auth.md:11`
    - Skipping — `front/openapi-fetch/middleware-auth.md:52`
    - Early Response — `front/openapi-fetch/middleware-auth.md:67`
    - Throwing — `front/openapi-fetch/middleware-auth.md:99`
    - Error Handling — `front/openapi-fetch/middleware-auth.md:112`
    - Ejecting middleware — `front/openapi-fetch/middleware-auth.md:150`
    - Handling statefulness — `front/openapi-fetch/middleware-auth.md:166`
  - Auth — `front/openapi-fetch/middleware-auth.md:186`
    - Basic auth — `front/openapi-fetch/middleware-auth.md:190`
    - Conditional auth — `front/openapi-fetch/middleware-auth.md:230`

## openapi-fetch/testing.md

- Testing — `front/openapi-fetch/testing.md:7`
  - Mocking Requests — `front/openapi-fetch/testing.md:11`
  - Mocking Responses — `front/openapi-fetch/testing.md:40`

## react/compiler-debugging.md

  - Understanding Compiler Behavior — `front/react/compiler-debugging.md:19`
    - Compiler Errors vs Runtime Issues — `front/react/compiler-debugging.md:23`
  - Common Breaking Patterns — `front/react/compiler-debugging.md:32`
  - Debugging Workflow — `front/react/compiler-debugging.md:42`
    - Compiler Build Errors — `front/react/compiler-debugging.md:46`
    - Runtime Issues — `front/react/compiler-debugging.md:53`
    - 1. Temporarily Disable Compilation — `front/react/compiler-debugging.md:57`
    - 2. Fix Issues Step by Step — `front/react/compiler-debugging.md:72`
  - Reporting Compiler Bugs — `front/react/compiler-debugging.md:79`
  - Next Steps — `front/react/compiler-debugging.md:92`

## react/compiler-incremental-adoption.md

  - Why Incremental Adoption? — `front/react/compiler-incremental-adoption.md:22`
  - Approaches to Incremental Adoption — `front/react/compiler-incremental-adoption.md:32`
  - Directory-Based Adoption with Babel Overrides — `front/react/compiler-incremental-adoption.md:42`
    - Basic Configuration — `front/react/compiler-incremental-adoption.md:46`
    - Expanding Coverage — `front/react/compiler-incremental-adoption.md:67`
    - With Compiler Options — `front/react/compiler-incremental-adoption.md:94`
  - Opt-in Mode with "use memo" — `front/react/compiler-incremental-adoption.md:124`
    - Annotation Mode Configuration — `front/react/compiler-incremental-adoption.md:132`
    - Using the Directive — `front/react/compiler-incremental-adoption.md:145`
  - Runtime Feature Flags with Gating — `front/react/compiler-incremental-adoption.md:178`
    - How Gating Works — `front/react/compiler-incremental-adoption.md:182`
    - Gating Configuration — `front/react/compiler-incremental-adoption.md:186`
    - Implementing the Feature Flag — `front/react/compiler-incremental-adoption.md:202`
  - Troubleshooting Adoption — `front/react/compiler-incremental-adoption.md:214`
  - Next Steps — `front/react/compiler-incremental-adoption.md:223`

## react/compiler-installation.md

  - Prerequisites — `front/react/compiler-installation.md:19`
  - Installation — `front/react/compiler-installation.md:23`
  - Basic Setup — `front/react/compiler-installation.md:43`
    - Babel — `front/react/compiler-installation.md:53`
    - Vite — `front/react/compiler-installation.md:67`
    - Next.js — `front/react/compiler-installation.md:129`
    - React Router — `front/react/compiler-installation.md:133`
    - Webpack — `front/react/compiler-installation.md:164`
    - Expo — `front/react/compiler-installation.md:168`
    - Metro (React Native) — `front/react/compiler-installation.md:172`
    - Rspack — `front/react/compiler-installation.md:176`
    - Rsbuild — `front/react/compiler-installation.md:180`
  - ESLint Integration — `front/react/compiler-installation.md:185`
  - Verify Your Setup — `front/react/compiler-installation.md:202`
    - Check React DevTools — `front/react/compiler-installation.md:206`
    - Check Build Output — `front/react/compiler-installation.md:220`
  - Troubleshooting — `front/react/compiler-installation.md:240`
    - Opting out specific components — `front/react/compiler-installation.md:242`
  - Next Steps — `front/react/compiler-installation.md:257`

## react/compiler-introduction.md

  - What does React Compiler do? — `front/react/compiler-introduction.md:21`
    - Before React Compiler — `front/react/compiler-introduction.md:25`
    - After React Compiler — `front/react/compiler-introduction.md:66`
      - What kind of memoization does React Compiler add? — `front/react/compiler-introduction.md:93`
      - Optimizing Re-renders — `front/react/compiler-introduction.md:102`
      - Expensive calculations also get memoized — `front/react/compiler-introduction.md:127`
  - Should I try out the compiler? — `front/react/compiler-introduction.md:152`
    - Is it safe to use? — `front/react/compiler-introduction.md:156`
  - What build tools are supported? — `front/react/compiler-introduction.md:160`
  - What should I do about useMemo, useCallback, and React.memo? — `front/react/compiler-introduction.md:168`
  - Try React Compiler — `front/react/compiler-introduction.md:178`
  - Additional resources — `front/react/compiler-introduction.md:190`

## react/learn-choosing-the-state-structure.md

  - Principles for structuring state — `front/react/learn-choosing-the-state-structure.md:21`
  - Group related state — `front/react/learn-choosing-the-state-structure.md:35`
  - Avoid contradictions in state — `front/react/learn-choosing-the-state-structure.md:106`
  - Avoid redundant state — `front/react/learn-choosing-the-state-structure.md:228`
      - Don't mirror props in state — `front/react/learn-choosing-the-state-structure.md:349`
  - Avoid duplication in state — `front/react/learn-choosing-the-state-structure.md:380`
  - Avoid deeply nested state — `front/react/learn-choosing-the-state-structure.md:573`
      - Improving memory usage — `front/react/learn-choosing-the-state-structure.md:1467`
      - Fix a component that's not updating — `front/react/learn-choosing-the-state-structure.md:1838`
      - Fix a broken packing list — `front/react/learn-choosing-the-state-structure.md:2001`
      - Fix the disappearing selection — `front/react/learn-choosing-the-state-structure.md:2285`
      - Implement multiple selection — `front/react/learn-choosing-the-state-structure.md:2505`

## react/learn-conditional-rendering.md

  - Conditionally returning JSX — `front/react/learn-conditional-rendering.md:21`
    - Conditionally returning nothing with `null` — `front/react/learn-conditional-rendering.md:109`
  - Conditionally including JSX — `front/react/learn-conditional-rendering.md:159`
    - Conditional (ternary) operator (`? :`) — `front/react/learn-conditional-rendering.md:184`
      - Are these two examples fully equivalent? — `front/react/learn-conditional-rendering.md:211`
    - Logical AND operator (`&&`) — `front/react/learn-conditional-rendering.md:263`
    - Conditionally assigning JSX to a variable — `front/react/learn-conditional-rendering.md:330`
      - Show an icon for incomplete items with `? :` — `front/react/learn-conditional-rendering.md:459`
      - Show the item importance with `&&` — `front/react/learn-conditional-rendering.md:539`
      - Refactor a series of `? :` to `if` and variables — `front/react/learn-conditional-rendering.md:635`

## react/learn-escape-hatches.md

  - Referencing values with refs — `front/react/learn-escape-hatches.md:26`
  - Manipulating the DOM with refs — `front/react/learn-escape-hatches.md:67`
  - Synchronizing with Effects — `front/react/learn-escape-hatches.md:102`
  - You Might Not Need An Effect — `front/react/learn-escape-hatches.md:196`
  - Lifecycle of reactive effects — `front/react/learn-escape-hatches.md:240`
  - Separating events from Effects — `front/react/learn-escape-hatches.md:315`
  - Removing Effect dependencies — `front/react/learn-escape-hatches.md:588`
  - Reusing logic with custom Hooks — `front/react/learn-escape-hatches.md:749`
  - What's next? — `front/react/learn-escape-hatches.md:842`

## react/learn-extracting-state-logic-into-a-reducer.md

  - Consolidate state logic with a reducer — `front/react/learn-extracting-state-logic-into-a-reducer.md:22`
    - Step 1: Move from setting state to dispatching actions — `front/react/learn-extracting-state-logic-into-a-reducer.md:192`
    - Step 2: Write a reducer function — `front/react/learn-extracting-state-logic-into-a-reducer.md:289`
      - Why are reducers called this way? — `front/react/learn-extracting-state-logic-into-a-reducer.md:384`
    - Step 3: Use the reducer from your component — `front/react/learn-extracting-state-logic-into-a-reducer.md:462`
  - Comparing `useState` and `useReducer` — `front/react/learn-extracting-state-logic-into-a-reducer.md:869`
  - Writing reducers well — `front/react/learn-extracting-state-logic-into-a-reducer.md:881`
  - Writing concise reducers with Immer — `front/react/learn-extracting-state-logic-into-a-reducer.md:888`
      - Dispatch actions from event handlers — `front/react/learn-extracting-state-logic-into-a-reducer.md:1104`
      - Clear the input on sending a message — `front/react/learn-extracting-state-logic-into-a-reducer.md:1416`
      - Restore input values when switching between tabs — `front/react/learn-extracting-state-logic-into-a-reducer.md:1865`
      - Implement `useReducer` from scratch — `front/react/learn-extracting-state-logic-into-a-reducer.md:2246`

## react/learn-keeping-components-pure.md

  - Purity: Components as formulas — `front/react/learn-keeping-components-pure.md:21`
  - Side Effects: (un)intended consequences — `front/react/learn-keeping-components-pure.md:90`
      - Detecting impure calculations with StrictMode — `front/react/learn-keeping-components-pure.md:152`
    - Local mutation: Your component's little secret — `front/react/learn-keeping-components-pure.md:166`
  - Where you _can_ cause side effects — `front/react/learn-keeping-components-pure.md:194`
      - Why does React care about purity? — `front/react/learn-keeping-components-pure.md:206`
      - Fix a broken clock — `front/react/learn-keeping-components-pure.md:234`
      - Fix a broken profile — `front/react/learn-keeping-components-pure.md:371`
      - Fix a broken story tray — `front/react/learn-keeping-components-pure.md:580`

## react/learn-lifecycle-of-reactive-effects.md

  - The lifecycle of an Effect — `front/react/learn-lifecycle-of-reactive-effects.md:26`
    - Why synchronization may need to happen more than once — `front/react/learn-lifecycle-of-reactive-effects.md:87`
    - How React re-synchronizes your Effect — `front/react/learn-lifecycle-of-reactive-effects.md:134`
    - Thinking from the Effect's perspective — `front/react/learn-lifecycle-of-reactive-effects.md:167`
    - How React verifies that your Effect can re-synchronize — `front/react/learn-lifecycle-of-reactive-effects.md:209`
    - How React knows that it needs to re-synchronize the Effect — `front/react/learn-lifecycle-of-reactive-effects.md:291`
    - Each Effect represents a separate synchronization process — `front/react/learn-lifecycle-of-reactive-effects.md:317`
  - Effects "react" to reactive values — `front/react/learn-lifecycle-of-reactive-effects.md:355`
    - What an Effect with empty dependencies means — `front/react/learn-lifecycle-of-reactive-effects.md:475`
    - All variables declared in the component body are reactive — `front/react/learn-lifecycle-of-reactive-effects.md:555`
      - Can global or mutable values be dependencies? — `front/react/learn-lifecycle-of-reactive-effects.md:584`
    - React verifies that you specified every reactive value as a dependency — `front/react/learn-lifecycle-of-reactive-effects.md:596`
    - What to do when you don't want to re-synchronize — `front/react/learn-lifecycle-of-reactive-effects.md:698`
      - Fix reconnecting on every keystroke — `front/react/learn-lifecycle-of-reactive-effects.md:780`
      - Switch synchronization on and off — `front/react/learn-lifecycle-of-reactive-effects.md:940`
      - Investigate a stale value bug — `front/react/learn-lifecycle-of-reactive-effects.md:1122`
      - Fix a connection switch — `front/react/learn-lifecycle-of-reactive-effects.md:1320`
      - Populate a chain of select boxes — `front/react/learn-lifecycle-of-reactive-effects.md:1622`

## react/learn-managing-state.md

  - Reacting to input with state — `front/react/learn-managing-state.md:25`
  - Choosing the state structure — `front/react/learn-managing-state.md:117`
  - Sharing state between components — `front/react/learn-managing-state.md:234`
  - Preserving and resetting state — `front/react/learn-managing-state.md:305`
  - Extracting state logic into a reducer — `front/react/learn-managing-state.md:505`
  - Passing data deeply with context — `front/react/learn-managing-state.md:702`
  - Scaling up with reducer and context — `front/react/learn-managing-state.md:804`
  - What's next? — `front/react/learn-managing-state.md:1013`

## react/learn-manipulating-the-dom-with-refs.md

  - Getting a ref to the node — `front/react/learn-manipulating-the-dom-with-refs.md:22`
    - Example: Focusing a text input — `front/react/learn-manipulating-the-dom-with-refs.md:49`
    - Example: Scrolling to an element — `front/react/learn-manipulating-the-dom-with-refs.md:87`
      - How to manage a list of refs using a ref callback — `front/react/learn-manipulating-the-dom-with-refs.md:198`
  - Accessing another component's DOM nodes — `front/react/learn-manipulating-the-dom-with-refs.md:357`
      - Exposing a subset of the API with an imperative handle — `front/react/learn-manipulating-the-dom-with-refs.md:413`
  - When React attaches the refs — `front/react/learn-manipulating-the-dom-with-refs.md:455`
      - Flushing state updates synchronously with flushSync — `front/react/learn-manipulating-the-dom-with-refs.md:470`
  - Best practices for DOM manipulation with refs — `front/react/learn-manipulating-the-dom-with-refs.md:603`
      - Play and pause the video — `front/react/learn-manipulating-the-dom-with-refs.md:673`
      - Focus the search field — `front/react/learn-manipulating-the-dom-with-refs.md:769`
      - Scrolling an image carousel — `front/react/learn-manipulating-the-dom-with-refs.md:833`
      - Focus the search field with separate components — `front/react/learn-manipulating-the-dom-with-refs.md:1095`

## react/learn-passing-data-deeply-with-context.md

  - The problem with passing props — `front/react/learn-passing-data-deeply-with-context.md:22`
  - Context: an alternative to passing props — `front/react/learn-passing-data-deeply-with-context.md:45`
    - Step 1: Create the context — `front/react/learn-passing-data-deeply-with-context.md:231`
    - Step 2: Use the context — `front/react/learn-passing-data-deeply-with-context.md:315`
    - Step 3: Provide the context — `front/react/learn-passing-data-deeply-with-context.md:451`
  - Using and providing context from the same component — `front/react/learn-passing-data-deeply-with-context.md:575`
  - Context passes through intermediate components — `front/react/learn-passing-data-deeply-with-context.md:708`
  - Before you use context — `front/react/learn-passing-data-deeply-with-context.md:845`
  - Use cases for context — `front/react/learn-passing-data-deeply-with-context.md:856`
      - Replace prop drilling with context — `front/react/learn-passing-data-deeply-with-context.md:882`

## react/learn-passing-props-to-a-component.md

  - Familiar props — `front/react/learn-passing-props-to-a-component.md:23`
  - Passing props to a component — `front/react/learn-passing-props-to-a-component.md:58`
    - Step 1: Pass props to the child component — `front/react/learn-passing-props-to-a-component.md:72`
    - Step 2: Read props inside the child component — `front/react/learn-passing-props-to-a-component.md:95`
  - Specifying a default value for a prop — `front/react/learn-passing-props-to-a-component.md:209`
  - Forwarding props with the JSX spread syntax — `front/react/learn-passing-props-to-a-component.md:223`
  - Passing JSX as children — `front/react/learn-passing-props-to-a-component.md:258`
  - How props change over time — `front/react/learn-passing-props-to-a-component.md:358`
      - Extract a component — `front/react/learn-passing-props-to-a-component.md:434`
      - Adjust the image size based on a prop — `front/react/learn-passing-props-to-a-component.md:736`
      - Passing JSX in a `children` prop — `front/react/learn-passing-props-to-a-component.md:928`

## react/learn-preserving-and-resetting-state.md

  - State is tied to a position in the render tree — `front/react/learn-preserving-and-resetting-state.md:21`
  - Same component at the same position preserves state — `front/react/learn-preserving-and-resetting-state.md:279`
  - Different components at the same position reset state — `front/react/learn-preserving-and-resetting-state.md:487`
  - Resetting state at the same position — `front/react/learn-preserving-and-resetting-state.md:744`
    - Option 1: Rendering a component in different positions — `front/react/learn-preserving-and-resetting-state.md:826`
    - Option 2: Resetting state with a key — `front/react/learn-preserving-and-resetting-state.md:928`
    - Resetting a form with a key — `front/react/learn-preserving-and-resetting-state.md:1022`
      - Preserving state for removed components — `front/react/learn-preserving-and-resetting-state.md:1228`
      - Fix disappearing input text — `front/react/learn-preserving-and-resetting-state.md:1253`
      - Swap two form fields — `front/react/learn-preserving-and-resetting-state.md:1404`
      - Reset a detail form — `front/react/learn-preserving-and-resetting-state.md:1538`
      - Clear an image while it's loading — `front/react/learn-preserving-and-resetting-state.md:1847`
      - Fix misplaced state in the list — `front/react/learn-preserving-and-resetting-state.md:1991`

## react/learn-queueing-a-series-of-state-updates.md

  - React batches state updates — `front/react/learn-queueing-a-series-of-state-updates.md:20`
  - Updating the same state multiple times before the next render — `front/react/learn-queueing-a-series-of-state-updates.md:70`
    - What happens if you update state after replacing it — `front/react/learn-queueing-a-series-of-state-updates.md:132`
    - What happens if you replace state after updating it — `front/react/learn-queueing-a-series-of-state-updates.md:190`
    - Naming conventions — `front/react/learn-queueing-a-series-of-state-updates.md:253`
      - Fix a request counter — `front/react/learn-queueing-a-series-of-state-updates.md:277`
      - Implement the state queue yourself — `front/react/learn-queueing-a-series-of-state-updates.md:373`

## react/learn-reacting-to-input-with-state.md

  - How declarative UI compares to imperative — `front/react/learn-reacting-to-input-with-state.md:21`
  - Thinking about UI declaratively — `front/react/learn-reacting-to-input-with-state.md:144`
    - Step 1: Identify your component's different visual states — `front/react/learn-reacting-to-input-with-state.md:154`
      - Displaying many visual states at once — `front/react/learn-reacting-to-input-with-state.md:245`
    - Step 2: Determine what triggers those state changes — `front/react/learn-reacting-to-input-with-state.md:316`
    - Step 3: Represent the state in memory with `useState` — `front/react/learn-reacting-to-input-with-state.md:353`
    - Step 4: Remove any non-essential state variables — `front/react/learn-reacting-to-input-with-state.md:378`
      - Eliminating “impossible” states with a reducer — `front/react/learn-reacting-to-input-with-state.md:400`
    - Step 5: Connect the event handlers to set state — `front/react/learn-reacting-to-input-with-state.md:406`
      - Add and remove a CSS class — `front/react/learn-reacting-to-input-with-state.md:508`
      - Profile editor — `front/react/learn-reacting-to-input-with-state.md:707`
      - Refactor the imperative solution without React — `front/react/learn-reacting-to-input-with-state.md:909`

## react/learn-referencing-values-with-refs.md

  - Adding a ref to your component — `front/react/learn-referencing-values-with-refs.md:22`
  - Example: building a stopwatch — `front/react/learn-referencing-values-with-refs.md:77`
  - Differences between refs and state — `front/react/learn-referencing-values-with-refs.md:175`
      - How does useRef work inside? — `front/react/learn-referencing-values-with-refs.md:241`
  - When to use refs — `front/react/learn-referencing-values-with-refs.md:259`
  - Best practices for refs — `front/react/learn-referencing-values-with-refs.md:269`
  - Refs and the DOM — `front/react/learn-referencing-values-with-refs.md:287`
      - Fix a broken chat input — `front/react/learn-referencing-values-with-refs.md:306`
      - Fix a component failing to re-render — `front/react/learn-referencing-values-with-refs.md:417`
      - Fix debouncing — `front/react/learn-referencing-values-with-refs.md:467`
      - Read the latest state — `front/react/learn-referencing-values-with-refs.md:582`

## react/learn-removing-effect-dependencies.md

  - Dependencies should match the code — `front/react/learn-removing-effect-dependencies.md:23`
    - To remove a dependency, prove that it's not a dependency — `front/react/learn-removing-effect-dependencies.md:176`
    - To change the dependencies, change the code — `front/react/learn-removing-effect-dependencies.md:270`
      - Why is suppressing the dependency linter so dangerous? — `front/react/learn-removing-effect-dependencies.md:302`
  - Removing unnecessary dependencies — `front/react/learn-removing-effect-dependencies.md:363`
    - Should this code move to an event handler? — `front/react/learn-removing-effect-dependencies.md:373`
    - Is your Effect doing several unrelated things? — `front/react/learn-removing-effect-dependencies.md:442`
    - Are you reading some state to calculate the next state? — `front/react/learn-removing-effect-dependencies.md:558`
    - Do you want to read a value without "reacting" to its changes? — `front/react/learn-removing-effect-dependencies.md:612`
      - Wrapping an event handler from the props — `front/react/learn-removing-effect-dependencies.md:685`
      - Separating reactive and non-reactive code — `front/react/learn-removing-effect-dependencies.md:738`
    - Does some reactive value change unintentionally? — `front/react/learn-removing-effect-dependencies.md:759`
      - Move static objects and functions outside your component — `front/react/learn-removing-effect-dependencies.md:887`
      - Move dynamic objects and functions inside your Effect — `front/react/learn-removing-effect-dependencies.md:934`
      - Read primitive values from objects — `front/react/learn-removing-effect-dependencies.md:1071`
      - Calculate primitive values from functions — `front/react/learn-removing-effect-dependencies.md:1119`
      - Fix a resetting interval — `front/react/learn-removing-effect-dependencies.md:1172`
      - Fix a retriggering animation — `front/react/learn-removing-effect-dependencies.md:1244`
      - Fix a reconnecting chat — `front/react/learn-removing-effect-dependencies.md:1476`
      - Fix a reconnecting chat, again — `front/react/learn-removing-effect-dependencies.md:1769`

## react/learn-render-and-commit.md

  - Step 1: Trigger a render — `front/react/learn-render-and-commit.md:34`
    - Initial render — `front/react/learn-render-and-commit.md:41`
    - Re-renders when state updates — `front/react/learn-render-and-commit.md:70`
  - Step 2: React renders your components — `front/react/learn-render-and-commit.md:80`
      - Optimizing performance — `front/react/learn-render-and-commit.md:145`
  - Step 3: React commits changes to the DOM — `front/react/learn-render-and-commit.md:151`
  - Epilogue: Browser paint — `front/react/learn-render-and-commit.md:199`

## react/learn-rendering-lists.md

  - Rendering data from arrays — `front/react/learn-rendering-lists.md:21`
  - Filtering arrays of items — `front/react/learn-rendering-lists.md:100`
  - Keeping list items in order with `key` — `front/react/learn-rendering-lists.md:271`
      - Displaying several DOM nodes for each list item — `front/react/learn-rendering-lists.md:381`
    - Where to get your `key` — `front/react/learn-rendering-lists.md:404`
    - Rules of keys — `front/react/learn-rendering-lists.md:411`
    - Why does React need keys? — `front/react/learn-rendering-lists.md:416`
      - Splitting a list in two — `front/react/learn-rendering-lists.md:447`
      - Nested lists in one component — `front/react/learn-rendering-lists.md:889`
      - Extracting a list item component — `front/react/learn-rendering-lists.md:983`
      - List with a separator — `front/react/learn-rendering-lists.md:1091`

## react/learn-responding-to-events.md

  - Adding event handlers — `front/react/learn-responding-to-events.md:21`
    - Reading props in event handlers — `front/react/learn-responding-to-events.md:135`
    - Passing event handlers as props — `front/react/learn-responding-to-events.md:172`
    - Naming event handler props — `front/react/learn-responding-to-events.md:234`
  - Event propagation — `front/react/learn-responding-to-events.md:325`
    - Stopping propagation — `front/react/learn-responding-to-events.md:368`
      - Capture phase events — `front/react/learn-responding-to-events.md:427`
    - Passing handlers as alternative to propagation — `front/react/learn-responding-to-events.md:448`
    - Preventing default behavior — `front/react/learn-responding-to-events.md:469`
  - Can event handlers have side effects? — `front/react/learn-responding-to-events.md:521`
      - Fix an event handler — `front/react/learn-responding-to-events.md:545`
      - Wire up the events — `front/react/learn-responding-to-events.md:626`

## react/learn-reusing-logic-with-custom-hooks.md

  - Custom Hooks: Sharing logic between components — `front/react/learn-reusing-logic-with-custom-hooks.md:22`
    - Extracting your own custom Hook from a component — `front/react/learn-reusing-logic-with-custom-hooks.md:105`
    - Hook names always start with `use` — `front/react/learn-reusing-logic-with-custom-hooks.md:220`
      - Should all functions called during rendering start with the use prefix? — `front/react/learn-reusing-logic-with-custom-hooks.md:239`
    - Custom Hooks let you share stateful logic, not state itself — `front/react/learn-reusing-logic-with-custom-hooks.md:294`
  - Passing reactive values between Hooks — `front/react/learn-reusing-logic-with-custom-hooks.md:450`
    - Passing event handlers to custom Hooks — `front/react/learn-reusing-logic-with-custom-hooks.md:840`
  - When to use custom Hooks — `front/react/learn-reusing-logic-with-custom-hooks.md:1092`
      - Keep your custom Hooks focused on concrete high-level use cases — `front/react/learn-reusing-logic-with-custom-hooks.md:1178`
    - Custom Hooks help you migrate to better patterns — `front/react/learn-reusing-logic-with-custom-hooks.md:1265`
      - Will React provide any built-in solution for data fetching? — `front/react/learn-reusing-logic-with-custom-hooks.md:1416`
    - There is more than one way to do it — `front/react/learn-reusing-logic-with-custom-hooks.md:1453`
      - Extract a `useCounter` Hook — `front/react/learn-reusing-logic-with-custom-hooks.md:1890`
      - Make the counter delay configurable — `front/react/learn-reusing-logic-with-custom-hooks.md:1962`
      - Extract `useInterval` out of `useCounter` — `front/react/learn-reusing-logic-with-custom-hooks.md:2064`
      - Fix a resetting interval — `front/react/learn-reusing-logic-with-custom-hooks.md:2157`
      - Implement a staggering movement — `front/react/learn-reusing-logic-with-custom-hooks.md:2290`

## react/learn-scaling-up-with-reducer-and-context.md

  - Combining a reducer with context — `front/react/learn-scaling-up-with-reducer-and-context.md:21`
    - Step 1: Create the context — `front/react/learn-scaling-up-with-reducer-and-context.md:244`
    - Step 2: Put state and dispatch into context — `front/react/learn-scaling-up-with-reducer-and-context.md:455`
    - Step 3: Use context anywhere in the tree — `front/react/learn-scaling-up-with-reducer-and-context.md:676`
  - Moving all wiring into a single file — `front/react/learn-scaling-up-with-reducer-and-context.md:904`

## react/learn-separating-events-from-effects.md

  - Choosing between event handlers and Effects — `front/react/learn-separating-events-from-effects.md:23`
    - Event handlers run in response to specific interactions — `front/react/learn-separating-events-from-effects.md:34`
    - Effects run whenever synchronization is needed — `front/react/learn-separating-events-from-effects.md:57`
  - Reactive values and reactive logic — `front/react/learn-separating-events-from-effects.md:159`
    - Logic inside event handlers is not reactive — `front/react/learn-separating-events-from-effects.md:184`
    - Logic inside Effects is reactive — `front/react/learn-separating-events-from-effects.md:204`
  - Extracting non-reactive logic out of Effects — `front/react/learn-separating-events-from-effects.md:229`
    - Declaring an Effect Event — `front/react/learn-separating-events-from-effects.md:403`
    - Reading latest props and state with Effect Events — `front/react/learn-separating-events-from-effects.md:575`
      - Is it okay to suppress the dependency linter instead? — `front/react/learn-separating-events-from-effects.md:700`
    - Limitations of Effect Events — `front/react/learn-separating-events-from-effects.md:853`
      - Fix a variable that doesn't update — `front/react/learn-separating-events-from-effects.md:930`
      - Fix a freezing counter — `front/react/learn-separating-events-from-effects.md:1045`
      - Fix a non-adjustable delay — `front/react/learn-separating-events-from-effects.md:1166`
      - Fix a delayed notification — `front/react/learn-separating-events-from-effects.md:1313`

## react/learn-sharing-state-between-components.md

  - Lifting state up by example — `front/react/learn-sharing-state-between-components.md:20`
    - Step 1: Remove state from the child components — `front/react/learn-sharing-state-between-components.md:106`
    - Step 2: Pass hardcoded data from the common parent — `front/react/learn-sharing-state-between-components.md:122`
    - Step 3: Add state to the common parent — `front/react/learn-sharing-state-between-components.md:179`
      - Controlled and uncontrolled components — `front/react/learn-sharing-state-between-components.md:291`
  - A single source of truth for each state — `front/react/learn-sharing-state-between-components.md:305`
      - Synced inputs — `front/react/learn-sharing-state-between-components.md:326`
      - Filtering a list — `front/react/learn-sharing-state-between-components.md:432`

## react/learn-state-as-a-snapshot.md

  - Setting state triggers renders — `front/react/learn-state-as-a-snapshot.md:22`
  - Rendering takes a snapshot in time — `front/react/learn-state-as-a-snapshot.md:74`
  - State over time — `front/react/learn-state-as-a-snapshot.md:177`
      - Implement a traffic light — `front/react/learn-state-as-a-snapshot.md:330`

## react/learn-synchronizing-with-effects.md

  - What are Effects and how are they different from events? — `front/react/learn-synchronizing-with-effects.md:23`
  - You might not need an Effect — `front/react/learn-synchronizing-with-effects.md:42`
  - How to write an Effect — `front/react/learn-synchronizing-with-effects.md:46`
    - Step 1: Declare an Effect — `front/react/learn-synchronizing-with-effects.md:56`
    - Step 2: Specify the Effect dependencies — `front/react/learn-synchronizing-with-effects.md:231`
      - Why was the ref omitted from the dependency array? — `front/react/learn-synchronizing-with-effects.md:430`
    - Step 3: Add cleanup if needed — `front/react/learn-synchronizing-with-effects.md:466`
  - How to handle the Effect firing twice in development? — `front/react/learn-synchronizing-with-effects.md:595`
      - Don't use refs to prevent Effects from firing — `front/react/learn-synchronizing-with-effects.md:605`
    - Controlling non-React widgets — `front/react/learn-synchronizing-with-effects.md:630`
    - Subscribing to events — `front/react/learn-synchronizing-with-effects.md:655`
    - Triggering animations — `front/react/learn-synchronizing-with-effects.md:671`
    - Fetching data — `front/react/learn-synchronizing-with-effects.md:687`
      - What are good alternatives to data fetching in Effects? — `front/react/learn-synchronizing-with-effects.md:726`
    - Sending analytics — `front/react/learn-synchronizing-with-effects.md:744`
    - Not an Effect: Initializing the application — `front/react/learn-synchronizing-with-effects.md:760`
    - Not an Effect: Buying a product — `front/react/learn-synchronizing-with-effects.md:777`
  - Putting it all together — `front/react/learn-synchronizing-with-effects.md:801`
      - Each render has its own Effects — `front/react/learn-synchronizing-with-effects.md:871`
      - Initial render — `front/react/learn-synchronizing-with-effects.md:889`
      - Re-render with same dependencies — `front/react/learn-synchronizing-with-effects.md:913`
      - Re-render with different dependencies — `front/react/learn-synchronizing-with-effects.md:939`
      - Unmount — `front/react/learn-synchronizing-with-effects.md:969`
      - Development-only behaviors — `front/react/learn-synchronizing-with-effects.md:973`
      - Focus a field on mount — `front/react/learn-synchronizing-with-effects.md:995`
      - Focus a field conditionally — `front/react/learn-synchronizing-with-effects.md:1161`
      - Fix an interval that fires twice — `front/react/learn-synchronizing-with-effects.md:1340`
      - Fix fetching inside an Effect — `front/react/learn-synchronizing-with-effects.md:1467`

## react/learn-thinking-in-react.md

  - Start with the mockup — `front/react/learn-thinking-in-react.md:13`
  - Step 1: Break the UI into a component hierarchy — `front/react/learn-thinking-in-react.md:36`
  - Step 2: Build a static version in React — `front/react/learn-thinking-in-react.md:76`
  - Step 3: Find the minimal but complete representation of UI state — `front/react/learn-thinking-in-react.md:210`
      - Props vs State — `front/react/learn-thinking-in-react.md:242`
  - Step 4: Identify where your state should live — `front/react/learn-thinking-in-react.md:253`
  - Step 5: Add inverse data flow — `front/react/learn-thinking-in-react.md:465`
  - Where to go from here — `front/react/learn-thinking-in-react.md:663`

## react/learn-typescript.md

  - Installation — `front/react/learn-typescript.md:23`
    - Adding TypeScript to an existing React project — `front/react/learn-typescript.md:32`
  - TypeScript with React Components — `front/react/learn-typescript.md:46`
  - Example Hooks — `front/react/learn-typescript.md:127`
    - `useState` — `front/react/learn-typescript.md:133`
    - `useReducer` — `front/react/learn-typescript.md:169`
    - `useContext` — `front/react/learn-typescript.md:245`
    - `useMemo` — `front/react/learn-typescript.md:332`
    - `useCallback` — `front/react/learn-typescript.md:348`
  - Useful Types — `front/react/learn-typescript.md:388`
    - DOM Events — `front/react/learn-typescript.md:392`
    - Children — `front/react/learn-typescript.md:430`
    - Style Props — `front/react/learn-typescript.md:454`
  - Further learning — `front/react/learn-typescript.md:464`

## react/learn-understanding-your-ui-as-a-tree.md

  - Your UI as a tree — `front/react/learn-understanding-your-ui-as-a-tree.md:23`
  - The Render Tree — `front/react/learn-understanding-your-ui-as-a-tree.md:34`
      - Where are the HTML tags in the render tree? — `front/react/learn-understanding-your-ui-as-a-tree.md:138`
  - The Module Dependency Tree — `front/react/learn-understanding-your-ui-as-a-tree.md:262`

## react/learn-updating-arrays-in-state.md

  - Updating arrays without mutation — `front/react/learn-updating-arrays-in-state.md:21`
    - Adding to an array — `front/react/learn-updating-arrays-in-state.md:49`
    - Removing from an array — `front/react/learn-updating-arrays-in-state.md:157`
    - Transforming an array — `front/react/learn-updating-arrays-in-state.md:213`
    - Replacing items in an array — `front/react/learn-updating-arrays-in-state.md:283`
    - Inserting into an array — `front/react/learn-updating-arrays-in-state.md:337`
    - Making other changes to an array — `front/react/learn-updating-arrays-in-state.md:401`
  - Updating objects inside arrays — `front/react/learn-updating-arrays-in-state.md:458`
    - Write concise update logic with Immer — `front/react/learn-updating-arrays-in-state.md:659`
      - Update an item in the shopping cart — `front/react/learn-updating-arrays-in-state.md:794`
      - Remove an item from the shopping cart — `front/react/learn-updating-arrays-in-state.md:921`
      - Fix the mutations using non-mutative methods — `front/react/learn-updating-arrays-in-state.md:1082`
      - Fix the mutations using Immer — `front/react/learn-updating-arrays-in-state.md:1415`

## react/learn-updating-objects-in-state.md

  - What's a mutation? — `front/react/learn-updating-objects-in-state.md:22`
  - Treat state as read-only — `front/react/learn-updating-objects-in-state.md:52`
      - Local mutation is fine — `front/react/learn-updating-objects-in-state.md:175`
  - Copying objects with the spread syntax — `front/react/learn-updating-objects-in-state.md:206`
      - Using a single event handler for multiple fields — `front/react/learn-updating-objects-in-state.md:382`
  - Updating a nested object — `front/react/learn-updating-objects-in-state.md:452`
      - Objects are not really nested — `front/react/learn-updating-objects-in-state.md:603`
    - Write concise update logic with Immer — `front/react/learn-updating-objects-in-state.md:657`
      - How does Immer work? — `front/react/learn-updating-objects-in-state.md:671`
      - Why is mutating state not recommended in React? — `front/react/learn-updating-objects-in-state.md:799`
      - Fix incorrect state updates — `front/react/learn-updating-objects-in-state.md:829`
      - Find and fix the mutation — `front/react/learn-updating-objects-in-state.md:977`
      - Update an object with Immer — `front/react/learn-updating-objects-in-state.md:1292`

## react/learn-you-might-not-need-an-effect.md

  - How to remove unnecessary Effects — `front/react/learn-you-might-not-need-an-effect.md:24`
    - Updating state based on props or state — `front/react/learn-you-might-not-need-an-effect.md:35`
    - Caching expensive calculations — `front/react/learn-you-might-not-need-an-effect.md:67`
      - How to tell if a calculation is expensive? — `front/react/learn-you-might-not-need-an-effect.md:138`
    - Resetting all state when a prop changes — `front/react/learn-you-might-not-need-an-effect.md:166`
    - Adjusting some state when a prop changes — `front/react/learn-you-might-not-need-an-effect.md:207`
    - Sharing logic between event handlers — `front/react/learn-you-might-not-need-an-effect.md:263`
    - Sending a POST request — `front/react/learn-you-might-not-need-an-effect.md:314`
    - Chains of computations — `front/react/learn-you-might-not-need-an-effect.md:371`
    - Initializing the application — `front/react/learn-you-might-not-need-an-effect.md:463`
    - Notifying parent components about state changes — `front/react/learn-you-might-not-need-an-effect.md:516`
    - Passing data to the parent — `front/react/learn-you-might-not-need-an-effect.md:600`
    - Subscribing to an external store — `front/react/learn-you-might-not-need-an-effect.md:640`
    - Fetching data — `front/react/learn-you-might-not-need-an-effect.md:702`
      - Transform data without Effects — `front/react/learn-you-might-not-need-an-effect.md:816`
      - Cache a calculation without Effects — `front/react/learn-you-might-not-need-an-effect.md:1013`
      - Reset state without Effects — `front/react/learn-you-might-not-need-an-effect.md:1281`
      - Submit a form without Effects — `front/react/learn-you-might-not-need-an-effect.md:1611`

## react/ref-StrictMode.md

  - Reference — `front/react/ref-StrictMode.md:25`
    - `<StrictMode>` — `front/react/ref-StrictMode.md:27`
      - Props — `front/react/ref-StrictMode.md:52`
      - Caveats — `front/react/ref-StrictMode.md:56`
  - Usage — `front/react/ref-StrictMode.md:62`
    - Enabling Strict Mode for entire app — `front/react/ref-StrictMode.md:64`
    - Enabling Strict Mode for a part of the app — `front/react/ref-StrictMode.md:102`
    - Fixing bugs found by double rendering in development — `front/react/ref-StrictMode.md:135`
    - Fixing bugs found by re-running Effects in development — `front/react/ref-StrictMode.md:516`
    - Fixing bugs found by re-running ref callbacks in development — `front/react/ref-StrictMode.md:838`
    - Fixing deprecation warnings enabled by Strict Mode — `front/react/ref-StrictMode.md:1247`

## react/ref-Suspense.md

  - Reference — `front/react/ref-Suspense.md:24`
    - `<Suspense>` — `front/react/ref-Suspense.md:26`
      - Props — `front/react/ref-Suspense.md:28`
      - Caveats — `front/react/ref-Suspense.md:33`
    - What activates a Suspense boundary — `front/react/ref-Suspense.md:44`
      - Suspense-enabled frameworks — `front/react/ref-Suspense.md:58`
  - Usage — `front/react/ref-Suspense.md:68`
    - Displaying a fallback while content is loading — `front/react/ref-Suspense.md:70`
    - Revealing content together at once — `front/react/ref-Suspense.md:496`
    - Revealing nested content as it loads — `front/react/ref-Suspense.md:739`
    - Showing stale content while fresh content is loading — `front/react/ref-Suspense.md:1003`
    - Preventing already revealed content from hiding — `front/react/ref-Suspense.md:1344`
    - Indicating that a Transition is happening — `front/react/ref-Suspense.md:1962`
    - Resetting Suspense boundaries on navigation — `front/react/ref-Suspense.md:2265`
    - Providing a fallback for server errors and client-only content — `front/react/ref-Suspense.md:2362`
    - Providing a fallback for browser-only content — `front/react/ref-Suspense.md:2387`
    - Waiting for a stylesheet to load — `front/react/ref-Suspense.md:2539`
    - Animating from Suspense content — `front/react/ref-Suspense.md:2666`
    - Waiting for a font to load — `front/react/ref-Suspense.md:2904`
    - Waiting for an image to load — `front/react/ref-Suspense.md:3069`
    - Coordinating fonts, images, and stylesheets — `front/react/ref-Suspense.md:3200`
  - Troubleshooting — `front/react/ref-Suspense.md:3434`
    - How do I prevent the UI from being replaced by a fallback during an update? — `front/react/ref-Suspense.md:3436`

## react/ref-lazy.md

  - Reference — `front/react/ref-lazy.md:21`
    - `lazy(load)` — `front/react/ref-lazy.md:23`
      - Parameters — `front/react/ref-lazy.md:35`
      - Returns — `front/react/ref-lazy.md:39`
    - `load` function — `front/react/ref-lazy.md:45`
      - Parameters — `front/react/ref-lazy.md:47`
      - Returns — `front/react/ref-lazy.md:51`
  - Usage — `front/react/ref-lazy.md:57`
    - Lazy-loading components with Suspense — `front/react/ref-lazy.md:59`
  - Troubleshooting — `front/react/ref-lazy.md:186`
    - My `lazy` component's state gets reset unexpectedly — `front/react/ref-lazy.md:188`

## react/ref-memo.md

  - Reference — `front/react/ref-memo.md:27`
    - `memo(Component, arePropsEqual?)` — `front/react/ref-memo.md:29`
      - Parameters — `front/react/ref-memo.md:43`
      - Returns — `front/react/ref-memo.md:49`
  - Usage — `front/react/ref-memo.md:55`
    - Skipping re-rendering when props are unchanged — `front/react/ref-memo.md:57`
      - Should you add memo everywhere? — `front/react/ref-memo.md:121`
    - Updating a memoized component using state — `front/react/ref-memo.md:143`
    - Updating a memoized component using a context — `front/react/ref-memo.md:218`
    - Minimizing props changes — `front/react/ref-memo.md:278`
    - Specifying a custom comparison function — `front/react/ref-memo.md:334`
    - Do I still need React.memo if I use React Compiler? — `front/react/ref-memo.md:368`
  - Troubleshooting — `front/react/ref-memo.md:449`
    - My component re-renders when a prop is an object, array, or function — `front/react/ref-memo.md:450`

## react/ref-use.md

  - Reference — `front/react/ref-use.md:21`
    - `use(context)` — `front/react/ref-use.md:23`
      - Parameters — `front/react/ref-use.md:37`
      - Returns — `front/react/ref-use.md:41`
      - Caveats — `front/react/ref-use.md:45`
    - `use(promise)` — `front/react/ref-use.md:52`
      - Parameters — `front/react/ref-use.md:68`
      - Returns — `front/react/ref-use.md:72`
      - Caveats — `front/react/ref-use.md:76`
    - `use(browser())` — `front/react/ref-use.md:85`
      - Parameters — `front/react/ref-use.md:103`
      - Returns — `front/react/ref-use.md:107`
      - Caveats — `front/react/ref-use.md:111`
  - Usage (Context) — `front/react/ref-use.md:118`
    - Reading context with `use` — `front/react/ref-use.md:120`
    - Reading a Promise from context — `front/react/ref-use.md:259`
  - Usage (Promises) — `front/react/ref-use.md:286`
    - Reading a Promise with `use` — `front/react/ref-use.md:288`
      - Fetching data with `use` — `front/react/ref-use.md:313`
      - Fetching data with `useEffect` — `front/react/ref-use.md:416`
      - Why are Promises recreated on every render? — `front/react/ref-use.md:521`
    - Caching Promises for Client Components — `front/react/ref-use.md:556`
      - How to implement a promise cache — `front/react/ref-use.md:665`
    - Re-fetching data in Client Components — `front/react/ref-use.md:724`
    - Preloading data on hover — `front/react/ref-use.md:869`
    - Streaming data from server to client — `front/react/ref-use.md:1049`
      - Should I resolve a Promise in a Server or Client Component? — `front/react/ref-use.md:1149`
    - Displaying an error with an Error Boundary — `front/react/ref-use.md:1209`
  - Usage (Browser) — `front/react/ref-use.md:1331`
    - Rendering a component only in the browser — `front/react/ref-use.md:1333`
  - Troubleshooting — `front/react/ref-use.md:1485`
    - I'm getting an error: "Suspense Exception: This is not a real error!" — `front/react/ref-use.md:1487`
    - I'm getting a warning: "A component was suspended by an uncached promise" — `front/react/ref-use.md:1520`

## react/ref-useActionState.md

  - Reference — `front/react/ref-useActionState.md:21`
    - `useActionState(reducerAction, initialState, permalink?)` — `front/react/ref-useActionState.md:23`
      - Parameters — `front/react/ref-useActionState.md:42`
      - Returns — `front/react/ref-useActionState.md:50`
      - Caveats — `front/react/ref-useActionState.md:58`
    - `reducerAction` function — `front/react/ref-useActionState.md:78`
      - Parameters — `front/react/ref-useActionState.md:93`
      - Returns — `front/react/ref-useActionState.md:99`
      - Caveats — `front/react/ref-useActionState.md:103`
      - Why is it called `reducerAction`? — `front/react/ref-useActionState.md:113`
  - Usage — `front/react/ref-useActionState.md:126`
    - Adding state to an Action — `front/react/ref-useActionState.md:128`
      - How `useActionState` queuing works — `front/react/ref-useActionState.md:266`
    - Using multiple Action types — `front/react/ref-useActionState.md:280`
      - How is `useActionState` different from `useReducer`? — `front/react/ref-useActionState.md:439`
    - Using with `useOptimistic` — `front/react/ref-useActionState.md:453`
    - Using with Action props — `front/react/ref-useActionState.md:615`
    - Cancelling queued Actions — `front/react/ref-useActionState.md:800`
    - Using with `<form>` Action props — `front/react/ref-useActionState.md:1033`
    - Handling errors — `front/react/ref-useActionState.md:1199`
  - Troubleshooting — `front/react/ref-useActionState.md:1383`
    - My `isPending` flag is not updating — `front/react/ref-useActionState.md:1385`
    - My Action cannot read form data — `front/react/ref-useActionState.md:1410`
    - My actions are being skipped — `front/react/ref-useActionState.md:1428`
    - My state doesn't reset — `front/react/ref-useActionState.md:1450`
    - I'm getting an error: "An async function with useActionState was called outside of a transition." — `front/react/ref-useActionState.md:1484`
    - I'm getting an error: "Cannot update action state while rendering" — `front/react/ref-useActionState.md:1544`

## react/ref-useCallback.md

  - Reference — `front/react/ref-useCallback.md:27`
    - `useCallback(fn, dependencies)` — `front/react/ref-useCallback.md:29`
      - Parameters — `front/react/ref-useCallback.md:47`
      - Returns — `front/react/ref-useCallback.md:53`
      - Caveats — `front/react/ref-useCallback.md:59`
  - Usage — `front/react/ref-useCallback.md:66`
    - Skipping re-rendering of components — `front/react/ref-useCallback.md:68`
      - How is useCallback related to useMemo? — `front/react/ref-useCallback.md:176`
      - Should you add useCallback everywhere? — `front/react/ref-useCallback.md:225`
      - Skipping re-rendering with `useCallback` and `memo` — `front/react/ref-useCallback.md:252`
      - Always re-rendering a component — `front/react/ref-useCallback.md:394`
    - Updating state from a memoized callback — `front/react/ref-useCallback.md:671`
    - Preventing an Effect from firing too often — `front/react/ref-useCallback.md:705`
    - Optimizing a custom Hook — `front/react/ref-useCallback.md:788`
  - Troubleshooting — `front/react/ref-useCallback.md:815`
    - Every time my component renders, `useCallback` returns a different function — `front/react/ref-useCallback.md:817`
    - I need to call `useCallback` for each list item in a loop, but it's not allowed — `front/react/ref-useCallback.md:869`

## react/ref-useContext.md

  - Reference — `front/react/ref-useContext.md:21`
    - `useContext(SomeContext)` — `front/react/ref-useContext.md:23`
      - Parameters — `front/react/ref-useContext.md:37`
      - Returns — `front/react/ref-useContext.md:41`
      - Caveats — `front/react/ref-useContext.md:45`
  - Usage — `front/react/ref-useContext.md:53`
    - Passing data deeply into the tree — `front/react/ref-useContext.md:56`
    - Updating data passed via context — `front/react/ref-useContext.md:180`
      - Updating a value via context — `front/react/ref-useContext.md:204`
      - Updating an object via context — `front/react/ref-useContext.md:308`
      - Multiple contexts — `front/react/ref-useContext.md:400`
      - Extracting providers to a component — `front/react/ref-useContext.md:567`
      - Scaling up with context and a reducer — `front/react/ref-useContext.md:742`
    - Specifying a fallback default value — `front/react/ref-useContext.md:952`
    - Overriding context for a part of the tree — `front/react/ref-useContext.md:1067`
      - Overriding a theme — `front/react/ref-useContext.md:1085`
      - Automatically nested headings — `front/react/ref-useContext.md:1191`
    - Optimizing re-renders when passing objects and functions — `front/react/ref-useContext.md:1293`
  - Troubleshooting — `front/react/ref-useContext.md:1348`
    - My component doesn't see the value from my provider — `front/react/ref-useContext.md:1350`
    - I am always getting `undefined` from my context although the default value is different — `front/react/ref-useContext.md:1358`

## react/ref-useDeferredValue.md

  - Reference — `front/react/ref-useDeferredValue.md:21`
    - `useDeferredValue(value, initialValue?)` — `front/react/ref-useDeferredValue.md:23`
      - Parameters — `front/react/ref-useDeferredValue.md:39`
      - Returns — `front/react/ref-useDeferredValue.md:45`
      - Caveats — `front/react/ref-useDeferredValue.md:49`
  - Usage — `front/react/ref-useDeferredValue.md:67`
    - Showing stale content while fresh content is loading — `front/react/ref-useDeferredValue.md:69`
      - How does deferring a value work under the hood? — `front/react/ref-useDeferredValue.md:417`
    - Indicating that the content is stale — `front/react/ref-useDeferredValue.md:433`
    - Deferring re-rendering for a part of the UI — `front/react/ref-useDeferredValue.md:601`
      - Deferred re-rendering of the list — `front/react/ref-useDeferredValue.md:648`
      - Unoptimized re-rendering of the list — `front/react/ref-useDeferredValue.md:726`
      - How is deferring a value different from debouncing and throttling? — `front/react/ref-useDeferredValue.md:815`

## react/ref-useEffect.md

  - Reference — `front/react/ref-useEffect.md:21`
    - `useEffect(setup, dependencies?)` — `front/react/ref-useEffect.md:23`
      - Parameters — `front/react/ref-useEffect.md:47`
      - Returns — `front/react/ref-useEffect.md:53`
      - Caveats — `front/react/ref-useEffect.md:57`
  - Usage — `front/react/ref-useEffect.md:77`
    - Connecting to an external system — `front/react/ref-useEffect.md:79`
      - Connecting to a chat server — `front/react/ref-useEffect.md:139`
      - Listening to a global browser event — `front/react/ref-useEffect.md:223`
      - Triggering an animation — `front/react/ref-useEffect.md:272`
      - Controlling a modal dialog — `front/react/ref-useEffect.md:371`
      - Tracking element visibility — `front/react/ref-useEffect.md:431`
    - Wrapping Effects in custom Hooks — `front/react/ref-useEffect.md:507`
      - Custom `useChatRoom` Hook — `front/react/ref-useEffect.md:546`
      - Custom `useWindowListener` Hook — `front/react/ref-useEffect.md:642`
      - Custom `useIntersectionObserver` Hook — `front/react/ref-useEffect.md:699`
    - Controlling a non-React widget — `front/react/ref-useEffect.md:791`
    - Fetching data with Effects — `front/react/ref-useEffect.md:899`
      - What are good alternatives to data fetching in Effects? — `front/react/ref-useEffect.md:1043`
    - Specifying reactive dependencies — `front/react/ref-useEffect.md:1063`
      - Passing a dependency array — `front/react/ref-useEffect.md:1148`
      - Passing an empty dependency array — `front/react/ref-useEffect.md:1245`
      - Passing no dependency array at all — `front/react/ref-useEffect.md:1322`
    - Updating state based on previous state from an Effect — `front/react/ref-useEffect.md:1423`
    - Removing unnecessary object dependencies — `front/react/ref-useEffect.md:1483`
    - Removing unnecessary function dependencies — `front/react/ref-useEffect.md:1586`
    - Reading the latest props and state from an Effect — `front/react/ref-useEffect.md:1694`
    - Displaying different content on the server and the client — `front/react/ref-useEffect.md:1731`
  - Troubleshooting — `front/react/ref-useEffect.md:1761`
    - My Effect runs twice when the component mounts — `front/react/ref-useEffect.md:1763`
    - My Effect runs after every re-render — `front/react/ref-useEffect.md:1773`
    - My Effect keeps re-running in an infinite cycle — `front/react/ref-useEffect.md:1814`
    - My cleanup logic runs even though my component didn't unmount — `front/react/ref-useEffect.md:1831`
    - My Effect does something visual, and I see a flicker before it runs — `front/react/ref-useEffect.md:1862`

## react/ref-useEffectEvent.md

  - Reference — `front/react/ref-useEffectEvent.md:21`
    - `useEffectEvent(callback)` — `front/react/ref-useEffectEvent.md:23`
      - Parameters — `front/react/ref-useEffectEvent.md:41`
      - Returns — `front/react/ref-useEffectEvent.md:45`
      - Caveats — `front/react/ref-useEffectEvent.md:51`
      - Why are Effect Events not stable? — `front/react/ref-useEffectEvent.md:60`
  - Usage — `front/react/ref-useEffectEvent.md:81`
    - Using an event in an Effect — `front/react/ref-useEffectEvent.md:84`
    - Using a timer with latest values — `front/react/ref-useEffectEvent.md:137`
    - Using an event listener with latest values — `front/react/ref-useEffectEvent.md:197`
    - Avoid reconnecting to external systems — `front/react/ref-useEffectEvent.md:263`
    - Using Effect Events in custom Hooks — `front/react/ref-useEffectEvent.md:410`
  - Troubleshooting — `front/react/ref-useEffectEvent.md:481`
    - I'm getting an error: "A function wrapped in useEffectEvent can't be called during rendering" — `front/react/ref-useEffectEvent.md:483`
    - I'm getting a lint error: "Functions returned from useEffectEvent must not be included in the dependency array" — `front/react/ref-useEffectEvent.md:509`
    - I'm getting a lint error: "... is a function created with useEffectEvent, and can only be called from Effects" — `front/react/ref-useEffectEvent.md:533`

## react/ref-useId.md

  - Reference — `front/react/ref-useId.md:21`
    - `useId()` — `front/react/ref-useId.md:23`
      - Parameters — `front/react/ref-useId.md:37`
      - Returns — `front/react/ref-useId.md:41`
      - Caveats — `front/react/ref-useId.md:45`
  - Usage — `front/react/ref-useId.md:57`
    - Generating unique IDs for accessibility attributes — `front/react/ref-useId.md:65`
      - Why is useId better than an incrementing counter? — `front/react/ref-useId.md:182`
    - Generating IDs for several related elements — `front/react/ref-useId.md:196`
    - Specifying a shared prefix for all generated IDs — `front/react/ref-useId.md:229`
    - Using the same ID prefix on the client and the server — `front/react/ref-useId.md:314`

## react/ref-useMemo.md

  - Reference — `front/react/ref-useMemo.md:27`
    - `useMemo(calculateValue, dependencies)` — `front/react/ref-useMemo.md:29`
      - Parameters — `front/react/ref-useMemo.md:47`
      - Returns — `front/react/ref-useMemo.md:53`
      - Caveats — `front/react/ref-useMemo.md:59`
  - Usage — `front/react/ref-useMemo.md:73`
    - Skipping expensive recalculations — `front/react/ref-useMemo.md:75`
      - How to tell if a calculation is expensive? — `front/react/ref-useMemo.md:122`
      - Should you add useMemo everywhere? — `front/react/ref-useMemo.md:152`
      - Skipping recalculation with `useMemo` — `front/react/ref-useMemo.md:178`
      - Always recalculating a value — `front/react/ref-useMemo.md:310`
    - Skipping re-rendering of components — `front/react/ref-useMemo.md:559`
      - Memoizing individual JSX nodes — `front/react/ref-useMemo.md:624`
      - Skipping re-rendering with `useMemo` and `memo` — `front/react/ref-useMemo.md:652`
      - Always re-rendering a component — `front/react/ref-useMemo.md:796`
    - Preventing an Effect from firing too often — `front/react/ref-useMemo.md:1067`
    - Memoizing a dependency of another Hook — `front/react/ref-useMemo.md:1143`
    - Memoizing a function — `front/react/ref-useMemo.md:1188`
  - Troubleshooting — `front/react/ref-useMemo.md:1243`
    - My calculation runs twice on every re-render — `front/react/ref-useMemo.md:1245`
    - My `useMemo` call is supposed to return an object, but returns undefined — `front/react/ref-useMemo.md:1293`
    - Every time my component renders, the calculation in `useMemo` re-runs — `front/react/ref-useMemo.md:1331`
    - I need to call `useMemo` for each list item in a loop, but it's not allowed — `front/react/ref-useMemo.md:1372`

## react/ref-useOptimistic.md

  - Reference — `front/react/ref-useOptimistic.md:21`
    - `useOptimistic(value, reducer?)` — `front/react/ref-useOptimistic.md:23`
      - Parameters — `front/react/ref-useOptimistic.md:40`
      - Returns — `front/react/ref-useOptimistic.md:45`
    - `set` functions, like `setOptimistic(optimisticState)` — `front/react/ref-useOptimistic.md:54`
      - Parameters — `front/react/ref-useOptimistic.md:71`
      - Returns — `front/react/ref-useOptimistic.md:76`
      - Caveats — `front/react/ref-useOptimistic.md:80`
      - How optimistic state works — `front/react/ref-useOptimistic.md:86`
      - Optimistic state is temporary — `front/react/ref-useOptimistic.md:121`
  - Usage — `front/react/ref-useOptimistic.md:147`
    - Adding optimistic state to a component — `front/react/ref-useOptimistic.md:149`
    - Using optimistic state in Action props — `front/react/ref-useOptimistic.md:206`
      - Why doesn't this need `startTransition`? — `front/react/ref-useOptimistic.md:271`
    - Adding optimistic state to Action props — `front/react/ref-useOptimistic.md:283`
    - Updating props or state optimistically — `front/react/ref-useOptimistic.md:376`
    - Updating multiple values together — `front/react/ref-useOptimistic.md:455`
      - Choosing between updaters and reducers — `front/react/ref-useOptimistic.md:543`
    - Optimistically adding to a list — `front/react/ref-useOptimistic.md:577`
    - Handling multiple `action` types — `front/react/ref-useOptimistic.md:659`
    - Optimistic delete with error recovery — `front/react/ref-useOptimistic.md:831`
  - Troubleshooting — `front/react/ref-useOptimistic.md:939`
    - I'm getting an error: "An optimistic state update occurred outside a Transition or Action" — `front/react/ref-useOptimistic.md:941`
    - I'm getting an error: "Cannot update optimistic state while rendering" — `front/react/ref-useOptimistic.md:981`
    - My optimistic updates show stale values — `front/react/ref-useOptimistic.md:1035`
    - I don't know if my optimistic update is pending — `front/react/ref-useOptimistic.md:1051`

## react/ref-useReducer.md

  - Reference — `front/react/ref-useReducer.md:21`
    - `useReducer(reducer, initialArg, init?)` — `front/react/ref-useReducer.md:23`
      - Parameters — `front/react/ref-useReducer.md:41`
      - Returns — `front/react/ref-useReducer.md:47`
      - Caveats — `front/react/ref-useReducer.md:54`
    - `dispatch` function — `front/react/ref-useReducer.md:62`
      - Parameters — `front/react/ref-useReducer.md:76`
      - Returns — `front/react/ref-useReducer.md:80`
      - Caveats — `front/react/ref-useReducer.md:84`
  - Usage — `front/react/ref-useReducer.md:94`
    - Adding a reducer to a component — `front/react/ref-useReducer.md:96`
    - Writing the reducer function — `front/react/ref-useReducer.md:167`
      - Form (object) — `front/react/ref-useReducer.md:256`
      - Todo list (array) — `front/react/ref-useReducer.md:322`
      - Writing concise update logic with Immer — `front/react/ref-useReducer.md:515`
    - Avoiding recreating the initial state — `front/react/ref-useReducer.md:729`
      - Passing the initializer function — `front/react/ref-useReducer.md:763`
      - Passing the initial state directly — `front/react/ref-useReducer.md:851`
  - Troubleshooting — `front/react/ref-useReducer.md:942`
    - I've dispatched an action, but logging gives me the old state value — `front/react/ref-useReducer.md:944`
    - I've dispatched an action, but the screen doesn't update — `front/react/ref-useReducer.md:976`
    - A part of my reducer state becomes undefined after dispatching — `front/react/ref-useReducer.md:1024`
    - My entire reducer state becomes undefined after dispatching — `front/react/ref-useReducer.md:1044`
    - I'm getting an error: "Too many re-renders" — `front/react/ref-useReducer.md:1066`
    - My reducer or initializer function runs twice — `front/react/ref-useReducer.md:1085`

## react/ref-useRef.md

  - Reference — `front/react/ref-useRef.md:21`
    - `useRef(initialValue)` — `front/react/ref-useRef.md:23`
      - Parameters — `front/react/ref-useRef.md:38`
      - Returns — `front/react/ref-useRef.md:42`
      - Caveats — `front/react/ref-useRef.md:50`
  - Usage — `front/react/ref-useRef.md:59`
    - Referencing a value with a ref — `front/react/ref-useRef.md:61`
      - Click counter — `front/react/ref-useRef.md:107`
      - A stopwatch — `front/react/ref-useRef.md:138`
    - Manipulating the DOM with a ref — `front/react/ref-useRef.md:239`
      - Focusing a text input — `front/react/ref-useRef.md:274`
      - Scrolling an image into view — `front/react/ref-useRef.md:305`
      - Playing and pausing a video — `front/react/ref-useRef.md:398`
      - Exposing a ref to your own component — `front/react/ref-useRef.md:451`
    - Avoiding recreating the ref contents — `front/react/ref-useRef.md:490`
      - How to avoid null checks when initializing useRef later — `front/react/ref-useRef.md:517`
  - Troubleshooting — `front/react/ref-useRef.md:543`
    - I can't get a ref to a custom component — `front/react/ref-useRef.md:545`

## react/ref-useState.md

  - Reference — `front/react/ref-useState.md:21`
    - `useState(initialState)` — `front/react/ref-useState.md:23`
      - Parameters — `front/react/ref-useState.md:41`
      - Returns — `front/react/ref-useState.md:46`
      - Caveats — `front/react/ref-useState.md:53`
    - `set` functions, like `setSomething(nextState)` — `front/react/ref-useState.md:60`
      - Parameters — `front/react/ref-useState.md:73`
      - Returns — `front/react/ref-useState.md:78`
      - Caveats — `front/react/ref-useState.md:82`
  - Usage — `front/react/ref-useState.md:98`
    - Adding state to a component — `front/react/ref-useState.md:100`
      - Counter (number) — `front/react/ref-useState.md:147`
      - Text field (string) — `front/react/ref-useState.md:175`
      - Checkbox (boolean) — `front/react/ref-useState.md:207`
      - Form (two variables) — `front/react/ref-useState.md:243`
    - Updating state based on the previous state — `front/react/ref-useState.md:283`
      - Is using an updater always preferred? — `front/react/ref-useState.md:323`
      - Passing the updater function — `front/react/ref-useState.md:337`
      - Passing the next state directly — `front/react/ref-useState.md:378`
    - Updating objects and arrays in state — `front/react/ref-useState.md:423`
      - Form (object) — `front/react/ref-useState.md:446`
      - Form (nested object) — `front/react/ref-useState.md:519`
      - List (array) — `front/react/ref-useState.md:631`
      - Writing concise update logic with Immer — `front/react/ref-useState.md:798`
    - Avoiding recreating the initial state — `front/react/ref-useState.md:889`
      - Passing the initializer function — `front/react/ref-useState.md:915`
      - Passing the initial state directly — `front/react/ref-useState.md:968`
    - Resetting state with a key — `front/react/ref-useState.md:1025`
    - Storing information from previous renders — `front/react/ref-useState.md:1076`
  - Troubleshooting — `front/react/ref-useState.md:1151`
    - I've updated the state, but logging gives me the old value — `front/react/ref-useState.md:1153`
    - I've updated the state, but the screen doesn't update — `front/react/ref-useState.md:1184`
    - I'm getting an error: "Too many re-renders" — `front/react/ref-useState.md:1205`
    - My initializer or updater function runs twice — `front/react/ref-useState.md:1224`
    - I'm trying to set state to a function, but it gets called instead — `front/react/ref-useState.md:1274`

## react/ref-useSyncExternalStore.md

  - Reference — `front/react/ref-useSyncExternalStore.md:21`
    - `useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot?)` — `front/react/ref-useSyncExternalStore.md:23`
      - Parameters — `front/react/ref-useSyncExternalStore.md:44`
      - Returns — `front/react/ref-useSyncExternalStore.md:52`
      - Caveats — `front/react/ref-useSyncExternalStore.md:56`
  - Usage — `front/react/ref-useSyncExternalStore.md:84`
    - Subscribing to an external store — `front/react/ref-useSyncExternalStore.md:86`
    - Subscribing to a browser API — `front/react/ref-useSyncExternalStore.md:180`
    - Extracting the logic to a custom Hook — `front/react/ref-useSyncExternalStore.md:246`
    - Adding support for server rendering — `front/react/ref-useSyncExternalStore.md:331`
  - Troubleshooting — `front/react/ref-useSyncExternalStore.md:376`
    - I'm getting an error: "The result of `getSnapshot` should be cached" — `front/react/ref-useSyncExternalStore.md:378`
    - My `subscribe` function gets called after every re-render — `front/react/ref-useSyncExternalStore.md:406`

## react/ref-useTransition.md

  - Reference — `front/react/ref-useTransition.md:21`
    - `useTransition()` — `front/react/ref-useTransition.md:23`
      - Parameters — `front/react/ref-useTransition.md:38`
      - Returns — `front/react/ref-useTransition.md:42`
    - `startTransition(action)` — `front/react/ref-useTransition.md:51`
      - Functions called in `startTransition` are called "Actions". — `front/react/ref-useTransition.md:70`
      - Parameters — `front/react/ref-useTransition.md:98`
      - Returns — `front/react/ref-useTransition.md:102`
      - Caveats — `front/react/ref-useTransition.md:106`
  - Usage — `front/react/ref-useTransition.md:124`
    - Perform non-blocking updates with Actions — `front/react/ref-useTransition.md:126`
      - Updating the quantity in an Action — `front/react/ref-useTransition.md:172`
      - Updating the quantity without an Action — `front/react/ref-useTransition.md:321`
    - Exposing `action` prop from components — `front/react/ref-useTransition.md:586`
    - Displaying a pending visual state — `front/react/ref-useTransition.md:759`
    - Preventing unwanted loading indicators — `front/react/ref-useTransition.md:910`
    - Building a Suspense-enabled router — `front/react/ref-useTransition.md:1240`
    - Displaying an error to users with an error boundary — `front/react/ref-useTransition.md:1570`
  - Troubleshooting — `front/react/ref-useTransition.md:1652`
    - Updating an input in a Transition doesn't work — `front/react/ref-useTransition.md:1654`
    - React doesn't treat my state update as a Transition — `front/react/ref-useTransition.md:1678`
    - React doesn't treat my state update after `await` as a Transition — `front/react/ref-useTransition.md:1713`
    - I want to call `useTransition` from outside a component — `front/react/ref-useTransition.md:1741`
    - The function I pass to `startTransition` executes immediately — `front/react/ref-useTransition.md:1751`
    - My state updates in Transitions are out of order — `front/react/ref-useTransition.md:1786`

## react/rules-index.md

  - Components and Hooks must be pure — `front/react/rules-index.md:27`
  - React calls Components and Hooks — `front/react/rules-index.md:39`
  - Rules of Hooks — `front/react/rules-index.md:48`

## react/rules-of-hooks.md

  - Only call Hooks at the top level — `front/react/rules-of-hooks.md:15`
  - Only call Hooks from React functions — `front/react/rules-of-hooks.md:120`

## react/rules-pure.md

    - Why does purity matter? — `front/react/rules-pure.md:17`
      - How does React run your code? — `front/react/rules-pure.md:29`
      - How to tell if code runs in render — `front/react/rules-pure.md:37`
  - Components and Hooks must be idempotent — `front/react/rules-pure.md:73`
  - Side effects must run outside of render — `front/react/rules-pure.md:127`
    - When is it okay to have mutation? — `front/react/rules-pure.md:139`
      - Local mutation — `front/react/rules-pure.md:141`
      - Lazy initialization — `front/react/rules-pure.md:178`
      - Changing the DOM — `front/react/rules-pure.md:189`
  - Props and state are immutable — `front/react/rules-pure.md:205`
    - Don't mutate Props — `front/react/rules-pure.md:211`
    - Don't mutate State — `front/react/rules-pure.md:228`
  - Return values and arguments to Hooks are immutable — `front/react/rules-pure.md:271`
  - Values are immutable after being passed to JSX — `front/react/rules-pure.md:330`

## react/rules-react-calls-components-and-hooks.md

  - Never call component functions directly — `front/react/rules-react-calls-components-and-hooks.md:15`
  - Never pass around Hooks as regular values — `front/react/rules-react-calls-components-and-hooks.md:44`
    - Don't dynamically mutate a Hook — `front/react/rules-react-calls-components-and-hooks.md:52`
    - Don't dynamically use Hooks — `front/react/rules-react-calls-components-and-hooks.md:75`

## shadcn/cli.md

  - init — `front/shadcn/cli.md:10`
  - add — `front/shadcn/cli.md:61`
  - apply — `front/shadcn/cli.md:94`
  - preset — `front/shadcn/cli.md:131`
    - preset decode — `front/shadcn/cli.md:139`
    - preset resolve — `front/shadcn/cli.md:162`
    - preset url — `front/shadcn/cli.md:189`
    - preset open — `front/shadcn/cli.md:211`
  - view — `front/shadcn/cli.md:235`
  - search — `front/shadcn/cli.md:272`
  - build — `front/shadcn/cli.md:319`
  - docs — `front/shadcn/cli.md:353`
  - info — `front/shadcn/cli.md:380`
  - migrate — `front/shadcn/cli.md:403`
    - migrate cn — `front/shadcn/cli.md:443`
    - migrate icons — `front/shadcn/cli.md:526`
    - migrate base-color — `front/shadcn/cli.md:562`
    - migrate rtl — `front/shadcn/cli.md:586`
    - migrate radix — `front/shadcn/cli.md:616`
  - eject — `front/shadcn/cli.md:660`

## shadcn/components-json.md

  - $schema — `front/shadcn/components-json.md:25`
  - style — `front/shadcn/components-json.md:35`
  - tailwind — `front/shadcn/components-json.md:47`
    - tailwind.config — `front/shadcn/components-json.md:53`
    - tailwind.css — `front/shadcn/components-json.md:65`
    - tailwind.baseColor — `front/shadcn/components-json.md:77`
    - tailwind.cssVariables — `front/shadcn/components-json.md:89`
    - tailwind.prefix — `front/shadcn/components-json.md:107`
  - rsc — `front/shadcn/components-json.md:119`
  - tsx — `front/shadcn/components-json.md:131`
  - aliases — `front/shadcn/components-json.md:143`
    - Using `tsconfig` or `jsconfig` paths — `front/shadcn/components-json.md:161`
    - Using `package.json#imports` — `front/shadcn/components-json.md:174`
    - aliases.utils — `front/shadcn/components-json.md:230`
    - aliases.components — `front/shadcn/components-json.md:242`
    - aliases.ui — `front/shadcn/components-json.md:254`
    - aliases.lib — `front/shadcn/components-json.md:268`
    - aliases.hooks — `front/shadcn/components-json.md:280`
  - registries — `front/shadcn/components-json.md:292`
    - Basic Configuration — `front/shadcn/components-json.md:298`
    - Advanced Configuration with Authentication — `front/shadcn/components-json.md:314`
    - Using Namespaced Registries — `front/shadcn/components-json.md:337`
    - Example: Multiple Registry Setup — `front/shadcn/components-json.md:352`

## shadcn/forms-tanstack-form.md

  - Demo — `front/shadcn/forms-tanstack-form.md:14`
  - Approach — `front/shadcn/forms-tanstack-form.md:32`
  - Anatomy — `front/shadcn/forms-tanstack-form.md:42`
  - Form — `front/shadcn/forms-tanstack-form.md:85`
    - Create a schema — `front/shadcn/forms-tanstack-form.md:87`
    - Set up the form — `front/shadcn/forms-tanstack-form.md:112`
    - Build the form — `front/shadcn/forms-tanstack-form.md:154`
    - Done — `front/shadcn/forms-tanstack-form.md:163`
  - Validation — `front/shadcn/forms-tanstack-form.md:169`
    - Client-side Validation — `front/shadcn/forms-tanstack-form.md:171`
    - Validation Modes — `front/shadcn/forms-tanstack-form.md:200`
  - Displaying Errors — `front/shadcn/forms-tanstack-form.md:224`
  - Working with Different Field Types — `front/shadcn/forms-tanstack-form.md:256`
    - Input — `front/shadcn/forms-tanstack-form.md:258`
    - Textarea — `front/shadcn/forms-tanstack-form.md:299`
    - Select — `front/shadcn/forms-tanstack-form.md:342`
    - Checkbox — `front/shadcn/forms-tanstack-form.md:393`
    - Radio Group — `front/shadcn/forms-tanstack-form.md:458`
    - Switch — `front/shadcn/forms-tanstack-form.md:512`
    - Complex Forms — `front/shadcn/forms-tanstack-form.md:553`
  - Resetting the Form — `front/shadcn/forms-tanstack-form.md:564`
  - Array Fields — `front/shadcn/forms-tanstack-form.md:574`
    - Array Field Structure — `front/shadcn/forms-tanstack-form.md:587`
    - Nested Fields — `front/shadcn/forms-tanstack-form.md:613`
    - Adding Items — `front/shadcn/forms-tanstack-form.md:661`
    - Removing Items — `front/shadcn/forms-tanstack-form.md:677`
    - Array Validation — `front/shadcn/forms-tanstack-form.md:694`

## shadcn/react-19.md

  - TL;DR — `front/shadcn/react-19.md:13`
  - What's happening? — `front/shadcn/react-19.md:19`
  - How to fix this — `front/shadcn/react-19.md:55`
    - Solution 1: `--force` or `--legacy-peer-deps` — `front/shadcn/react-19.md:57`
    - Solution 2: Use React 18 — `front/shadcn/react-19.md:86`
  - Using shadcn/ui on Next.js 15 — `front/shadcn/react-19.md:97`
    - Using pnpm, bun, or yarn — `front/shadcn/react-19.md:99`
    - Using npm — `front/shadcn/react-19.md:103`
  - Adding components — `front/shadcn/react-19.md:118`
  - Upgrade Status — `front/shadcn/react-19.md:124`
  - Recharts — `front/shadcn/react-19.md:150`

## shadcn/tailwind-v4.md

  - What's New — `front/shadcn/tailwind-v4.md:10`
  - Try It Out — `front/shadcn/tailwind-v4.md:25`
  - Upgrade Your Project — `front/shadcn/tailwind-v4.md:134`
    - 1. Follow the Tailwind v4 Upgrade Guide — `front/shadcn/tailwind-v4.md:149`
    - 2. Update your CSS variables — `front/shadcn/tailwind-v4.md:154`
    - 3. Update colors for charts — `front/shadcn/tailwind-v4.md:200`
    - 4. Use new `size-*` utility — `front/shadcn/tailwind-v4.md:219`
    - 5. Update your dependencies — `front/shadcn/tailwind-v4.md:228`
    - 6. Remove forwardRef — `front/shadcn/tailwind-v4.md:234`
      - Before — `front/shadcn/tailwind-v4.md:247`
      - After — `front/shadcn/tailwind-v4.md:263`
  - Changelog — `front/shadcn/tailwind-v4.md:280`
    - March 19, 2025 - Deprecate `tailwindcss-animate` — `front/shadcn/tailwind-v4.md:282`
    - March 12, 2025 - New Dark Mode Colors — `front/shadcn/tailwind-v4.md:300`

## shadcn/theming.md

  - Token Convention — `front/shadcn/theming.md:41`
  - Theme Tokens — `front/shadcn/theming.md:64`
  - Radius Scale — `front/shadcn/theming.md:95`
  - Adding New Tokens — `front/shadcn/theming.md:120`
  - Base Colors — `front/shadcn/theming.md:147`
  - Default Theme CSS — `front/shadcn/theming.md:153`
  - Without CSS Variables — `front/shadcn/theming.md:288`

## tailwind/adding-custom-styles.md

  - Customizing your theme — `front/tailwind/adding-custom-styles.md:14`
  - Using arbitrary values — `front/tailwind/adding-custom-styles.md:41`
    - Arbitrary properties — `front/tailwind/adding-custom-styles.md:87`
    - Arbitrary variants — `front/tailwind/adding-custom-styles.md:119`
    - Handling whitespace — `front/tailwind/adding-custom-styles.md:135`
    - Resolving ambiguities — `front/tailwind/adding-custom-styles.md:175`
  - Using custom CSS — `front/tailwind/adding-custom-styles.md:211`
    - Adding base styles — `front/tailwind/adding-custom-styles.md:225`
    - Adding component classes — `front/tailwind/adding-custom-styles.md:257`
    - Using variants — `front/tailwind/adding-custom-styles.md:301`
  - Adding custom utilities — `front/tailwind/adding-custom-styles.md:404`
    - Simple utilities — `front/tailwind/adding-custom-styles.md:406`
    - Complex utilities — `front/tailwind/adding-custom-styles.md:441`
    - Functional utilities — `front/tailwind/adding-custom-styles.md:454`
      - Matching theme values — `front/tailwind/adding-custom-styles.md:468`
      - Bare values — `front/tailwind/adding-custom-styles.md:489`
      - Literal values — `front/tailwind/adding-custom-styles.md:504`
      - Arbitrary values — `front/tailwind/adding-custom-styles.md:517`
      - Supporting theme, bare, and arbitrary values together — `front/tailwind/adding-custom-styles.md:532`
      - Default values — `front/tailwind/adding-custom-styles.md:585`
      - Negative values — `front/tailwind/adding-custom-styles.md:624`
      - Modifiers — `front/tailwind/adding-custom-styles.md:642`
      - Fractions — `front/tailwind/adding-custom-styles.md:659`
  - Adding custom variants — `front/tailwind/adding-custom-styles.md:674`

## tailwind/colors.md

  - Working with colors — `front/tailwind/colors.md:95`
    - Using color utilities — `front/tailwind/colors.md:97`
    - Adjusting opacity — `front/tailwind/colors.md:289`
    - Targeting dark mode — `front/tailwind/colors.md:370`
    - Referencing in CSS — `front/tailwind/colors.md:469`
  - Customizing your colors — `front/tailwind/colors.md:517`
    - Overriding default colors — `front/tailwind/colors.md:537`
    - Disabling default colors — `front/tailwind/colors.md:561`
    - Using a custom palette — `front/tailwind/colors.md:578`
    - Referencing other variables — `front/tailwind/colors.md:597`
  - Default color palette reference — `front/tailwind/colors.md:621`

## tailwind/dark-mode.md

  - Overview — `front/tailwind/dark-mode.md:11`
  - Toggling dark mode manually — `front/tailwind/dark-mode.md:112`
    - Using a data attribute — `front/tailwind/dark-mode.md:141`
    - With system theme support — `front/tailwind/dark-mode.md:168`

## tailwind/detecting-classes-in-source-files.md

  - Overview — `front/tailwind/detecting-classes-in-source-files.md:12`
    - How classes are detected — `front/tailwind/detecting-classes-in-source-files.md:18`
    - Dynamic class names — `front/tailwind/detecting-classes-in-source-files.md:67`
    - Which files are scanned — `front/tailwind/detecting-classes-in-source-files.md:135`
  - Explicitly registering sources — `front/tailwind/detecting-classes-in-source-files.md:147`
    - Setting your base path — `front/tailwind/detecting-classes-in-source-files.md:160`
    - Ignoring specific paths — `front/tailwind/detecting-classes-in-source-files.md:174`
    - Disabling automatic detection — `front/tailwind/detecting-classes-in-source-files.md:187`
  - Safelisting specific utilities — `front/tailwind/detecting-classes-in-source-files.md:202`
    - Safelisting variants — `front/tailwind/detecting-classes-in-source-files.md:223`
    - Safelisting with ranges — `front/tailwind/detecting-classes-in-source-files.md:254`
    - Explicitly excluding classes — `front/tailwind/detecting-classes-in-source-files.md:306`

## tailwind/functions-and-directives.md

  - Directives — `front/tailwind/functions-and-directives.md:8`
    - Subpath Imports — `front/tailwind/functions-and-directives.md:183`
  - Functions — `front/tailwind/functions-and-directives.md:214`
  - Compatibility — `front/tailwind/functions-and-directives.md:278`

## tailwind/hover-focus-and-other-states.md

  - Pseudo-classes — `front/tailwind/hover-focus-and-other-states.md:91`
    - :hover, :focus, and :active — `front/tailwind/hover-focus-and-other-states.md:93`
    - :first, :last, :odd, and :even — `front/tailwind/hover-focus-and-other-states.md:126`
    - :required and :disabled — `front/tailwind/hover-focus-and-other-states.md:339`
    - :has() — `front/tailwind/hover-focus-and-other-states.md:422`
      - Styling based on the descendants of a group — `front/tailwind/hover-focus-and-other-states.md:510`
      - Styling based on the descendants of a peer — `front/tailwind/hover-focus-and-other-states.md:618`
    - :not() — `front/tailwind/hover-focus-and-other-states.md:696`
    - Styling based on parent state — `front/tailwind/hover-focus-and-other-states.md:736`
      - Differentiating nested groups — `front/tailwind/hover-focus-and-other-states.md:793`
      - Arbitrary groups — `front/tailwind/hover-focus-and-other-states.md:937`
      - Implicit groups — `front/tailwind/hover-focus-and-other-states.md:991`
    - Styling based on sibling state — `front/tailwind/hover-focus-and-other-states.md:1011`
      - Differentiating peers — `front/tailwind/hover-focus-and-other-states.md:1075`
      - Arbitrary peers — `front/tailwind/hover-focus-and-other-states.md:1142`
  - Pseudo-elements — `front/tailwind/hover-focus-and-other-states.md:1202`
    - ::before and ::after — `front/tailwind/hover-focus-and-other-states.md:1204`
    - ::placeholder — `front/tailwind/hover-focus-and-other-states.md:1298`
    - ::file — `front/tailwind/hover-focus-and-other-states.md:1343`
    - ::marker — `front/tailwind/hover-focus-and-other-states.md:1384`
    - ::selection — `front/tailwind/hover-focus-and-other-states.md:1418`
    - ::first-line and ::first-letter — `front/tailwind/hover-focus-and-other-states.md:1468`
    - ::backdrop — `front/tailwind/hover-focus-and-other-states.md:1518`
  - Media and feature queries — `front/tailwind/hover-focus-and-other-states.md:1533`
    - Responsive breakpoints — `front/tailwind/hover-focus-and-other-states.md:1535`
    - prefers-color-scheme — `front/tailwind/hover-focus-and-other-states.md:1561`
    - prefers-reduced-motion — `front/tailwind/hover-focus-and-other-states.md:1651`
    - prefers-contrast — `front/tailwind/hover-focus-and-other-states.md:1711`
    - forced-colors — `front/tailwind/hover-focus-and-other-states.md:1760`
    - inverted-colors — `front/tailwind/hover-focus-and-other-states.md:1859`
    - pointer and any-pointer — `front/tailwind/hover-focus-and-other-states.md:1870`
    - orientation — `front/tailwind/hover-focus-and-other-states.md:1940`
    - scripting — `front/tailwind/hover-focus-and-other-states.md:1956`
    - print — `front/tailwind/hover-focus-and-other-states.md:1967`
    - @supports — `front/tailwind/hover-focus-and-other-states.md:1984`
    - @starting-style — `front/tailwind/hover-focus-and-other-states.md:2034`
  - Attribute selectors — `front/tailwind/hover-focus-and-other-states.md:2110`
    - ARIA states — `front/tailwind/hover-focus-and-other-states.md:2112`
    - Data attributes — `front/tailwind/hover-focus-and-other-states.md:2395`
    - RTL support — `front/tailwind/hover-focus-and-other-states.md:2447`
    - Open/closed state — `front/tailwind/hover-focus-and-other-states.md:2511`
    - Styling inert elements — `front/tailwind/hover-focus-and-other-states.md:2559`
  - Child selectors — `front/tailwind/hover-focus-and-other-states.md:2706`
    - Styling direct children — `front/tailwind/hover-focus-and-other-states.md:2708`
    - Styling all descendants — `front/tailwind/hover-focus-and-other-states.md:2772`
  - Custom variants — `front/tailwind/hover-focus-and-other-states.md:2855`
    - Using arbitrary variants — `front/tailwind/hover-focus-and-other-states.md:2857`
    - Registering a custom variant — `front/tailwind/hover-focus-and-other-states.md:2973`
  - Appendix — `front/tailwind/hover-focus-and-other-states.md:2992`
    - Quick reference — `front/tailwind/hover-focus-and-other-states.md:2994`
    - Pseudo-class reference — `front/tailwind/hover-focus-and-other-states.md:4501`
      - :hover — `front/tailwind/hover-focus-and-other-states.md:4505`
      - :focus — `front/tailwind/hover-focus-and-other-states.md:4516`
      - :focus-within — `front/tailwind/hover-focus-and-other-states.md:4525`
      - :focus-visible — `front/tailwind/hover-focus-and-other-states.md:4536`
      - :active — `front/tailwind/hover-focus-and-other-states.md:4545`
      - :visited — `front/tailwind/hover-focus-and-other-states.md:4554`
      - :target — `front/tailwind/hover-focus-and-other-states.md:4563`
      - :first-child — `front/tailwind/hover-focus-and-other-states.md:4574`
      - :last-child — `front/tailwind/hover-focus-and-other-states.md:4589`
      - :only-child — `front/tailwind/hover-focus-and-other-states.md:4604`
      - :nth-child(odd) — `front/tailwind/hover-focus-and-other-states.md:4619`
      - :nth-child(even) — `front/tailwind/hover-focus-and-other-states.md:4634`
      - :first-of-type — `front/tailwind/hover-focus-and-other-states.md:4649`
      - :last-of-type — `front/tailwind/hover-focus-and-other-states.md:4665`
      - :only-of-type — `front/tailwind/hover-focus-and-other-states.md:4682`
      - :nth-child() — `front/tailwind/hover-focus-and-other-states.md:4699`
      - :nth-last-child() — `front/tailwind/hover-focus-and-other-states.md:4716`
      - :nth-of-type() — `front/tailwind/hover-focus-and-other-states.md:4733`
      - :nth-last-of-type() — `front/tailwind/hover-focus-and-other-states.md:4750`
      - :empty — `front/tailwind/hover-focus-and-other-states.md:4767`
      - :disabled — `front/tailwind/hover-focus-and-other-states.md:4780`
      - :enabled — `front/tailwind/hover-focus-and-other-states.md:4789`
      - :checked — `front/tailwind/hover-focus-and-other-states.md:4798`
      - :indeterminate — `front/tailwind/hover-focus-and-other-states.md:4807`
      - :default — `front/tailwind/hover-focus-and-other-states.md:4816`
      - :optional — `front/tailwind/hover-focus-and-other-states.md:4825`
      - :required — `front/tailwind/hover-focus-and-other-states.md:4834`
      - :valid — `front/tailwind/hover-focus-and-other-states.md:4843`
      - :invalid — `front/tailwind/hover-focus-and-other-states.md:4852`
      - :user-valid — `front/tailwind/hover-focus-and-other-states.md:4861`
      - :user-invalid — `front/tailwind/hover-focus-and-other-states.md:4870`
      - :in-range — `front/tailwind/hover-focus-and-other-states.md:4879`
      - :out-of-range — `front/tailwind/hover-focus-and-other-states.md:4888`
      - :placeholder-shown — `front/tailwind/hover-focus-and-other-states.md:4897`
      - :details-content — `front/tailwind/hover-focus-and-other-states.md:4906`
      - :autofill — `front/tailwind/hover-focus-and-other-states.md:4918`
      - :read-only — `front/tailwind/hover-focus-and-other-states.md:4927`

## tailwind/responsive-design.md

  - Overview — `front/tailwind/responsive-design.md:11`
  - Working mobile-first — `front/tailwind/responsive-design.md:183`
    - Targeting mobile screens — `front/tailwind/responsive-design.md:189`
    - Targeting a breakpoint range — `front/tailwind/responsive-design.md:217`
    - Targeting a single breakpoint — `front/tailwind/responsive-design.md:286`
  - Using custom breakpoints — `front/tailwind/responsive-design.md:299`
    - Customizing your theme — `front/tailwind/responsive-design.md:301`
    - Removing default breakpoints — `front/tailwind/responsive-design.md:335`
    - Using arbitrary values — `front/tailwind/responsive-design.md:366`
  - Container queries — `front/tailwind/responsive-design.md:380`
    - What are container queries? — `front/tailwind/responsive-design.md:382`
    - Basic example — `front/tailwind/responsive-design.md:386`
    - Max-width container queries — `front/tailwind/responsive-design.md:403`
    - Container query ranges — `front/tailwind/responsive-design.md:417`
    - Named containers — `front/tailwind/responsive-design.md:431`
    - Using size containers — `front/tailwind/responsive-design.md:449`
    - Using custom container sizes — `front/tailwind/responsive-design.md:466`
    - Using container query units — `front/tailwind/responsive-design.md:511`
    - Container size reference — `front/tailwind/responsive-design.md:527`

## tailwind/styling-with-utility-classes.md

  - Overview — `front/tailwind/styling-with-utility-classes.md:15`
    - Why not just use inline styles? — `front/tailwind/styling-with-utility-classes.md:92`
  - Thinking in utility classes — `front/tailwind/styling-with-utility-classes.md:147`
    - Styling hover and focus states — `front/tailwind/styling-with-utility-classes.md:149`
    - Media queries and breakpoints — `front/tailwind/styling-with-utility-classes.md:212`
    - Targeting dark mode — `front/tailwind/styling-with-utility-classes.md:253`
    - Using class composition — `front/tailwind/styling-with-utility-classes.md:368`
    - Using arbitrary values — `front/tailwind/styling-with-utility-classes.md:398`
      - How does this even work? — `front/tailwind/styling-with-utility-classes.md:445`
    - Complex selectors — `front/tailwind/styling-with-utility-classes.md:482`
    - When to use inline styles — `front/tailwind/styling-with-utility-classes.md:558`
  - Managing duplication — `front/tailwind/styling-with-utility-classes.md:614`
    - Using loops — `front/tailwind/styling-with-utility-classes.md:694`
    - Using multi-cursor editing — `front/tailwind/styling-with-utility-classes.md:768`
    - Using components — `front/tailwind/styling-with-utility-classes.md:785`
    - Using custom CSS — `front/tailwind/styling-with-utility-classes.md:838`
  - Managing style conflicts — `front/tailwind/styling-with-utility-classes.md:896`
    - Conflicting utility classes — `front/tailwind/styling-with-utility-classes.md:898`
    - Using the important modifier — `front/tailwind/styling-with-utility-classes.md:936`
    - Using the important flag — `front/tailwind/styling-with-utility-classes.md:964`
    - Using the prefix option — `front/tailwind/styling-with-utility-classes.md:994`

## tailwind/theme.md

  - Overview — `front/tailwind/theme.md:12`
    - What are theme variables? — `front/tailwind/theme.md:18`
      - Why `@theme` instead of `:root`? — `front/tailwind/theme.md:56`
    - Relationship to utility classes — `front/tailwind/theme.md:64`
      - Relationship to variants — `front/tailwind/theme.md:105`
    - Theme variable namespaces — `front/tailwind/theme.md:131`
    - Default theme variables — `front/tailwind/theme.md:313`
  - Customizing your theme — `front/tailwind/theme.md:355`
    - Extending the default theme — `front/tailwind/theme.md:359`
    - Overriding the default theme — `front/tailwind/theme.md:383`
    - Using a custom theme — `front/tailwind/theme.md:428`
    - Defining animation keyframes — `front/tailwind/theme.md:454`
    - Referencing other variables — `front/tailwind/theme.md:480`
    - Generating all CSS variables — `front/tailwind/theme.md:520`
    - Sharing across projects — `front/tailwind/theme.md:535`
  - Using your theme variables — `front/tailwind/theme.md:567`
    - With custom CSS — `front/tailwind/theme.md:593`
    - With arbitrary values — `front/tailwind/theme.md:631`
    - Referencing in JavaScript — `front/tailwind/theme.md:649`
  - Default theme variable reference — `front/tailwind/theme.md:669`

## tanstack-query/caching.md

  - Basic Example — `front/tanstack-query/caching.md:10`

## tanstack-query/dependent-queries.md

  - useQuery dependent Query — `front/tanstack-query/dependent-queries.md:8`
  - useQueries dependent Query — `front/tanstack-query/dependent-queries.md:62`
  - A note about performance — `front/tanstack-query/dependent-queries.md:93`

## tanstack-query/important-defaults.md

  - Further Reading — `front/tanstack-query/important-defaults.md:49`

## tanstack-query/infinite-queries.md

  - Example — `front/tanstack-query/infinite-queries.md:24`
  - What happens when an infinite query needs to be refetched? — `front/tanstack-query/infinite-queries.md:120`
  - What if I want to implement a bi-directional infinite list? — `front/tanstack-query/infinite-queries.md:124`
  - What if I want to show the pages in reversed order? — `front/tanstack-query/infinite-queries.md:142`
  - What if I want to manually update the infinite query? — `front/tanstack-query/infinite-queries.md:161`
    - Manually removing first page: — `front/tanstack-query/infinite-queries.md:163`
    - Manually removing a single value from an individual page: — `front/tanstack-query/infinite-queries.md:176`
    - Keep only the first page: — `front/tanstack-query/infinite-queries.md:194`
  - What if I want to limit the number of pages? — `front/tanstack-query/infinite-queries.md:209`
  - What if my API doesn't return a cursor? — `front/tanstack-query/infinite-queries.md:235`
  - Further reading — `front/tanstack-query/infinite-queries.md:264`

## tanstack-query/initial-query-data.md

  - Using `initialData` to prepopulate a query — `front/tanstack-query/initial-query-data.md:16`
    - `staleTime` and `initialDataUpdatedAt` — `front/tanstack-query/initial-query-data.md:34`
    - Initial Data Function — `front/tanstack-query/initial-query-data.md:91`
    - Initial Data from Cache — `front/tanstack-query/initial-query-data.md:107`
    - Initial Data from the cache with `initialDataUpdatedAt` — `front/tanstack-query/initial-query-data.md:126`
    - Conditional Initial Data from Cache — `front/tanstack-query/initial-query-data.md:145`
  - Further reading — `front/tanstack-query/initial-query-data.md:173`

## tanstack-query/invalidations-from-mutations.md

  - Further reading — `front/tanstack-query/invalidations-from-mutations.md:55`

## tanstack-query/mutations.md

  - Resetting Mutation State — `front/tanstack-query/mutations.md:104`
  - Mutation Side Effects — `front/tanstack-query/mutations.md:139`
    - Consecutive mutations — `front/tanstack-query/mutations.md:220`
  - Promises — `front/tanstack-query/mutations.md:249`
  - Retry — `front/tanstack-query/mutations.md:270`
  - Persist mutations — `front/tanstack-query/mutations.md:287`
    - Persisting Offline mutations — `front/tanstack-query/mutations.md:347`
  - Mutation Scopes — `front/tanstack-query/mutations.md:399`
  - Further reading — `front/tanstack-query/mutations.md:417`

## tanstack-query/network-mode.md

  - Network Mode: online — `front/tanstack-query/network-mode.md:12`
  - Network Mode: always — `front/tanstack-query/network-mode.md:26`
  - Network Mode: offlineFirst — `front/tanstack-query/network-mode.md:34`
  - Devtools — `front/tanstack-query/network-mode.md:40`
  - Signature — `front/tanstack-query/network-mode.md:44`

## tanstack-query/optimistic-updates.md

  - Via the UI — `front/tanstack-query/optimistic-updates.md:10`
    - If the mutation and the query don't live in the same component — `front/tanstack-query/optimistic-updates.md:63`
  - Via the cache — `front/tanstack-query/optimistic-updates.md:88`
    - Updating a list of todos when adding a new todo — `front/tanstack-query/optimistic-updates.md:94`
    - Updating a single todo — `front/tanstack-query/optimistic-updates.md:131`
  - When to use what — `front/tanstack-query/optimistic-updates.md:186`
  - Further reading — `front/tanstack-query/optimistic-updates.md:194`

## tanstack-query/paginated-queries.md

  - Better Paginated Queries with `placeholderData` — `front/tanstack-query/paginated-queries.md:27`
  - Lagging Infinite Query results with `placeholderData` — `front/tanstack-query/paginated-queries.md:93`

## tanstack-query/parallel-queries.md

  - Manual Parallel Queries — `front/tanstack-query/parallel-queries.md:10`
  - Dynamic Parallel Queries with `useQueries` — `front/tanstack-query/parallel-queries.md:33`

## tanstack-query/placeholder-query-data.md

  - What is placeholder data? — `front/tanstack-query/placeholder-query-data.md:8`
  - Placeholder Data as a Value — `front/tanstack-query/placeholder-query-data.md:23`
    - Placeholder Data Memoization — `front/tanstack-query/placeholder-query-data.md:40`
  - Placeholder Data as a Function — `front/tanstack-query/placeholder-query-data.md:57`
    - Placeholder Data from Cache — `front/tanstack-query/placeholder-query-data.md:73`
  - Further reading — `front/tanstack-query/placeholder-query-data.md:99`

## tanstack-query/prefetching.md

  - Using `query` to prefetch — `front/tanstack-query/prefetching.md:21`
  - Prefetch in event handlers — `front/tanstack-query/prefetching.md:87`
  - Prefetch in components — `front/tanstack-query/prefetching.md:117`
    - Dependent Queries & Code Splitting — `front/tanstack-query/prefetching.md:290`
  - Router Integration — `front/tanstack-query/prefetching.md:388`
  - Manually Priming a Query — `front/tanstack-query/prefetching.md:451`
  - Further reading — `front/tanstack-query/prefetching.md:464`

## tanstack-query/queries.md

  - Query Basics — `front/tanstack-query/queries.md:8`
    - FetchStatus — `front/tanstack-query/queries.md:125`
    - Why two different states? — `front/tanstack-query/queries.md:133`
  - Further Reading — `front/tanstack-query/queries.md:147`

## tanstack-query/query-cancellation.md

  - Default behavior — `front/tanstack-query/query-cancellation.md:12`
  - Using `fetch` — `front/tanstack-query/query-cancellation.md:18`
  - Using `axios` [v0.22.0+](https://github.com/axios/axios/releases/tag/v0.22.0) — `front/tanstack-query/query-cancellation.md:47`
    - Using `axios` with version lower than v0.22.0 — `front/tanstack-query/query-cancellation.md:66`
  - Using `XMLHttpRequest` — `front/tanstack-query/query-cancellation.md:97`
  - Using `graphql-request` — `front/tanstack-query/query-cancellation.md:123`
  - Using `graphql-request` with version lower than v4.0.0 — `front/tanstack-query/query-cancellation.md:142`
  - Manual Cancellation — `front/tanstack-query/query-cancellation.md:162`
  - `Cancel Options` — `front/tanstack-query/query-cancellation.md:193`
  - Limitations — `front/tanstack-query/query-cancellation.md:211`

## tanstack-query/query-functions.md

  - Handling and Throwing Errors — `front/tanstack-query/query-functions.md:34`
  - Usage with `fetch` and other clients that do not throw by default — `front/tanstack-query/query-functions.md:58`
  - Query Function Variables — `front/tanstack-query/query-functions.md:79`
    - QueryFunctionContext — `front/tanstack-query/query-functions.md:102`

## tanstack-query/query-invalidation.md

  - Query Matching with `invalidateQueries` — `front/tanstack-query/query-invalidation.md:28`

## tanstack-query/query-keys.md

  - Simple Query Keys — `front/tanstack-query/query-keys.md:10`
  - Array Keys with variables — `front/tanstack-query/query-keys.md:29`
  - Query Keys are hashed deterministically! — `front/tanstack-query/query-keys.md:53`
  - If your query function depends on a variable, include it in your query key — `front/tanstack-query/query-keys.md:79`
  - Further reading — `front/tanstack-query/query-keys.md:100`

## tanstack-query/render-optimizations.md

  - structural sharing — `front/tanstack-query/render-optimizations.md:10`
    - referential identity — `front/tanstack-query/render-optimizations.md:16`
  - tracked properties — `front/tanstack-query/render-optimizations.md:20`
  - select — `front/tanstack-query/render-optimizations.md:28`
    - memoization — `front/tanstack-query/render-optimizations.md:50`
  - Further Reading — `front/tanstack-query/render-optimizations.md:75`

## tanstack-query/request-waterfalls.md

  - What is a Request Waterfall? — `front/tanstack-query/request-waterfalls.md:22`
  - Request Waterfalls & React Query — `front/tanstack-query/request-waterfalls.md:56`
    - Single Component Waterfalls / Serial Queries — `front/tanstack-query/request-waterfalls.md:72`
    - Nested Component Waterfalls — `front/tanstack-query/request-waterfalls.md:142`
    - Code Splitting — `front/tanstack-query/request-waterfalls.md:287`
  - Summary and takeaways — `front/tanstack-query/request-waterfalls.md:377`

## tanstack-query/suspense.md

    - throwOnError default — `front/tanstack-query/suspense.md:38`
  - Resetting Error Boundaries — `front/tanstack-query/suspense.md:60`
  - Fetch-on-render vs Render-as-you-fetch — `front/tanstack-query/suspense.md:123`
  - Suspense on the Server with streaming — `front/tanstack-query/suspense.md:129`

## tanstack-query/testing.md

  - Our First Test — `front/tanstack-query/testing.md:22`
  - Turn off retries — `front/tanstack-query/testing.md:57`
  - Set gcTime to Infinity with Jest — `front/tanstack-query/testing.md:77`
  - Testing Network Calls — `front/tanstack-query/testing.md:81`
  - Testing Load More / Infinite Scroll — `front/tanstack-query/testing.md:122`
  - Further reading — `front/tanstack-query/testing.md:178`

## tanstack-query/updates-from-mutation-responses.md

  - Immutability — `front/tanstack-query/updates-from-mutation-responses.md:58`

## tanstack-router/authenticated-routes.md

  - The `route.beforeLoad` Option — `front/tanstack-router/authenticated-routes.md:12`
  - Redirecting — `front/tanstack-router/authenticated-routes.md:32`
    - Handling Auth Check Failures — `front/tanstack-router/authenticated-routes.md:58`
- React — `front/tanstack-router/authenticated-routes.md:64`
- Solid — `front/tanstack-router/authenticated-routes.md:95`
  - Non-Redirected Authentication — `front/tanstack-router/authenticated-routes.md:136`
  - Authentication using React context/hooks — `front/tanstack-router/authenticated-routes.md:155`
- React — `front/tanstack-router/authenticated-routes.md:168`
- Solid — `front/tanstack-router/authenticated-routes.md:223`
- React — `front/tanstack-router/authenticated-routes.md:284`
- Solid — `front/tanstack-router/authenticated-routes.md:303`
  - Related How-To Guides — `front/tanstack-router/authenticated-routes.md:328`
  - Examples — `front/tanstack-router/authenticated-routes.md:336`

## tanstack-router/code-splitting.md

  - How does TanStack Router split code? — `front/tanstack-router/code-splitting.md:13`
  - Encapsulating a route's files into a directory — `front/tanstack-router/code-splitting.md:42`
  - Approaches to code splitting — `front/tanstack-router/code-splitting.md:59`
  - Using automatic code-splitting✨ — `front/tanstack-router/code-splitting.md:69`
  - Using the `.lazy.tsx` suffix — `front/tanstack-router/code-splitting.md:102`
    - Example code splitting with `.lazy.tsx` — `front/tanstack-router/code-splitting.md:118`
- React — `front/tanstack-router/code-splitting.md:126`
- Solid — `front/tanstack-router/code-splitting.md:142`
- React — `front/tanstack-router/code-splitting.md:166`
- Solid — `front/tanstack-router/code-splitting.md:177`
- React — `front/tanstack-router/code-splitting.md:194`
- Solid — `front/tanstack-router/code-splitting.md:208`
  - Using Virtual Routes — `front/tanstack-router/code-splitting.md:224`
- React — `front/tanstack-router/code-splitting.md:232`
- Solid — `front/tanstack-router/code-splitting.md:258`
- React — `front/tanstack-router/code-splitting.md:290`
- Solid — `front/tanstack-router/code-splitting.md:304`
  - Code-Based Splitting — `front/tanstack-router/code-splitting.md:322`
  - Data Loader Splitting — `front/tanstack-router/code-splitting.md:347`
- React — `front/tanstack-router/code-splitting.md:357`
- Solid — `front/tanstack-router/code-splitting.md:374`
  - Manually accessing Route APIs in other files with the `getRouteApi` helper — `front/tanstack-router/code-splitting.md:395`
- React — `front/tanstack-router/code-splitting.md:401`
- Solid — `front/tanstack-router/code-splitting.md:433`

## tanstack-router/creating-a-router.md

  - The `createRouter` function — `front/tanstack-router/creating-a-router.md:7`
- React — `front/tanstack-router/creating-a-router.md:13`
- Solid — `front/tanstack-router/creating-a-router.md:23`
  - Route Tree — `front/tanstack-router/creating-a-router.md:35`
    - Filesystem Route Tree — `front/tanstack-router/creating-a-router.md:41`
    - Code-Based Route Tree — `front/tanstack-router/creating-a-router.md:49`
  - Router Type Safety — `front/tanstack-router/creating-a-router.md:59`
- React — `front/tanstack-router/creating-a-router.md:68`
- Solid — `front/tanstack-router/creating-a-router.md:79`
  - 404 Not Found Route — `front/tanstack-router/creating-a-router.md:94`
  - Other Options — `front/tanstack-router/creating-a-router.md:109`

## tanstack-router/data-loading.md

  - The route loading lifecycle — `front/tanstack-router/data-loading.md:14`
  - To Router Cache or not to Router Cache? — `front/tanstack-router/data-loading.md:33`
  - Using the Router Cache — `front/tanstack-router/data-loading.md:56`
  - Route `loader`s — `front/tanstack-router/data-loading.md:60`
  - `loader` Parameters — `front/tanstack-router/data-loading.md:82`
  - Consuming data from `loader`s — `front/tanstack-router/data-loading.md:103`
- React — `front/tanstack-router/data-loading.md:115`
- Solid — `front/tanstack-router/data-loading.md:126`
  - Dependency-based Stale-While-Revalidate Caching — `front/tanstack-router/data-loading.md:139`
    - Key options — `front/tanstack-router/data-loading.md:150`
    - ⚠️ Some Important Defaults — `front/tanstack-router/data-loading.md:171`
    - Using `loaderDeps` to access search params — `front/tanstack-router/data-loading.md:179`
    - Using `staleTime` to control how long data is considered fresh — `front/tanstack-router/data-loading.md:224`
  - Choosing background vs blocking stale reloads — `front/tanstack-router/data-loading.md:247`
  - Turning off automatic stale reloads — `front/tanstack-router/data-loading.md:274`
  - Using `shouldReload` and `gcTime` to opt-out of caching — `front/tanstack-router/data-loading.md:300`
    - Opting out of caching while still preloading — `front/tanstack-router/data-loading.md:316`
  - Passing all loader events to an external cache — `front/tanstack-router/data-loading.md:329`
  - Using Router Context — `front/tanstack-router/data-loading.md:346`
- React — `front/tanstack-router/data-loading.md:373`
- Solid — `front/tanstack-router/data-loading.md:384`
  - Using Path Params — `front/tanstack-router/data-loading.md:424`
  - Using Route Context — `front/tanstack-router/data-loading.md:435`
  - Using Search Params in Loaders — `front/tanstack-router/data-loading.md:454`
    - Accessing Search Params via `routeOptions.loaderDeps` — `front/tanstack-router/data-loading.md:478`
  - Using the Abort Signal — `front/tanstack-router/data-loading.md:497`
  - Using the `preload` flag — `front/tanstack-router/data-loading.md:512`
  - Handling Slow Loaders — `front/tanstack-router/data-loading.md:526`
  - Showing a pending component — `front/tanstack-router/data-loading.md:533`
  - Avoiding Pending Component Flash — `front/tanstack-router/data-loading.md:542`
  - Handling Errors — `front/tanstack-router/data-loading.md:549`
    - Handling Errors with `routeOptions.onError` — `front/tanstack-router/data-loading.md:553`
    - Handling Errors with `routeOptions.onCatch` — `front/tanstack-router/data-loading.md:568`
    - Handling Errors with `routeOptions.errorComponent` — `front/tanstack-router/data-loading.md:582`
    - Using the default `ErrorComponent` — `front/tanstack-router/data-loading.md:654`

## tanstack-router/data-mutations.md

  - Invalidating TanStack Router after a mutation — `front/tanstack-router/data-mutations.md:42`
  - Long-term mutation State — `front/tanstack-router/data-mutations.md:85`
  - Using mutation keys — `front/tanstack-router/data-mutations.md:98`
  - Using the `router.subscribe` method — `front/tanstack-router/data-mutations.md:137`

## tanstack-router/external-data-loading.md

  - To **Store** or to **Coordinate**? — `front/tanstack-router/external-data-loading.md:13`
  - What data fetching libraries are supported? — `front/tanstack-router/external-data-loading.md:19`
  - Using Loaders to ensure data is loaded — `front/tanstack-router/external-data-loading.md:39`
  - A more realistic example using TanStack Query — `front/tanstack-router/external-data-loading.md:76`
    - Error handling with TanStack Query — `front/tanstack-router/external-data-loading.md:108`
  - SSR Dehydration/Hydration — `front/tanstack-router/external-data-loading.md:142`
  - Critical Dehydration/Hydration — `front/tanstack-router/external-data-loading.md:146`

## tanstack-router/link-options.md

    - Using `linkOptions` function to create re-usable options — `front/tanstack-router/link-options.md:22`
    - An array of `linkOptions` — `front/tanstack-router/link-options.md:69`

## tanstack-router/navigation.md

  - Everything is Relative — `front/tanstack-router/navigation.md:7`
  - Shared Navigation API — `front/tanstack-router/navigation.md:18`
    - `ToOptions` Interface — `front/tanstack-router/navigation.md:22`
    - `NavigateOptions` Interface — `front/tanstack-router/navigation.md:84`
    - `LinkOptions` Interface — `front/tanstack-router/navigation.md:113`
  - Navigation API — `front/tanstack-router/navigation.md:144`
  - `<Link>` Component — `front/tanstack-router/navigation.md:159`
    - Absolute Links — `front/tanstack-router/navigation.md:181`
- React — `front/tanstack-router/navigation.md:187`
- Solid — `front/tanstack-router/navigation.md:195`
    - Dynamic Links — `front/tanstack-router/navigation.md:205`
    - Relative Links — `front/tanstack-router/navigation.md:224`
    - Special relative paths: `"."` and `".."` — `front/tanstack-router/navigation.md:249`
    - Search Param Links — `front/tanstack-router/navigation.md:280`
    - Search Param Type Safety — `front/tanstack-router/navigation.md:313`
    - Hash Links — `front/tanstack-router/navigation.md:317`
    - Navigating with Optional Parameters — `front/tanstack-router/navigation.md:345`
      - Parameter Inheritance vs Removal — `front/tanstack-router/navigation.md:349`
      - Basic Optional Parameter Navigation — `front/tanstack-router/navigation.md:373`
      - Function-Style Parameter Updates — `front/tanstack-router/navigation.md:401`
      - Multiple Optional Parameters — `front/tanstack-router/navigation.md:434`
      - Mixed Required and Optional Parameters — `front/tanstack-router/navigation.md:464`
      - Advanced Optional Parameter Patterns — `front/tanstack-router/navigation.md:494`
      - Navigation with Search Params and Optional Parameters — `front/tanstack-router/navigation.md:546`
      - Imperative Navigation with Optional Parameters — `front/tanstack-router/navigation.md:570`
    - Active & Inactive Props — `front/tanstack-router/navigation.md:601`
    - The `data-status` attribute — `front/tanstack-router/navigation.md:625`
    - Active Options — `front/tanstack-router/navigation.md:629`
    - Passing `isActive` to children — `front/tanstack-router/navigation.md:692`
    - Link Preloading — `front/tanstack-router/navigation.md:711`
    - Link Preloading Delay — `front/tanstack-router/navigation.md:734`
  - `useNavigate` — `front/tanstack-router/navigation.md:746`
    - `navigate` Options — `front/tanstack-router/navigation.md:775`
  - `Navigate` Component — `front/tanstack-router/navigation.md:779`
  - `router.navigate` — `front/tanstack-router/navigation.md:791`
  - `useMatchRoute` and `<MatchRoute>` — `front/tanstack-router/navigation.md:795`

## tanstack-router/not-found-errors.md

  - Overview — `front/tanstack-router/not-found-errors.md:9`
  - The `notFoundMode` option — `front/tanstack-router/not-found-errors.md:28`
    - `notFoundMode: 'fuzzy'` — `front/tanstack-router/not-found-errors.md:37`
    - `notFoundMode: 'root'` — `front/tanstack-router/not-found-errors.md:62`
  - Configuring a route's `notFoundComponent` — `front/tanstack-router/not-found-errors.md:79`
  - Default Router-Wide Not Found Handling — `front/tanstack-router/not-found-errors.md:124`
  - Throwing your own `notFound` errors — `front/tanstack-router/not-found-errors.md:145`
  - Specifying Which Routes Handle Not Found Errors — `front/tanstack-router/not-found-errors.md:179`
    - Manually targeting the root route — `front/tanstack-router/not-found-errors.md:214`
    - Throwing Not Found Errors in Components — `front/tanstack-router/not-found-errors.md:228`
    - Data Loading Inside `notFoundComponent` — `front/tanstack-router/not-found-errors.md:234`
  - Usage With SSR — `front/tanstack-router/not-found-errors.md:265`
  - Migrating from `NotFoundRoute` — `front/tanstack-router/not-found-errors.md:269`

## tanstack-router/outlets.md

  - The `Outlet` Component — `front/tanstack-router/outlets.md:9`
- React — `front/tanstack-router/outlets.md:20`
- Solid — `front/tanstack-router/outlets.md:39`

## tanstack-router/path-params.md

- React — `front/tanstack-router/path-params.md:22`
- Solid — `front/tanstack-router/path-params.md:34`
  - Path Params can be used by child routes — `front/tanstack-router/path-params.md:48`
  - Path Params in Loaders — `front/tanstack-router/path-params.md:52`
  - Path Params in Components — `front/tanstack-router/path-params.md:74`
- React — `front/tanstack-router/path-params.md:80`
- Solid — `front/tanstack-router/path-params.md:93`
  - Path Params outside of Routes — `front/tanstack-router/path-params.md:110`
- React — `front/tanstack-router/path-params.md:116`
- Solid — `front/tanstack-router/path-params.md:125`
  - Prioritizing Parsed Path Param Routes — `front/tanstack-router/path-params.md:136`
  - Navigating with Path Params — `front/tanstack-router/path-params.md:162`
  - Prefixes and Suffixes for Path Params — `front/tanstack-router/path-params.md:192`
    - Defining Prefixes — `front/tanstack-router/path-params.md:198`
- React — `front/tanstack-router/path-params.md:204`
- Solid — `front/tanstack-router/path-params.md:218`
- React — `front/tanstack-router/path-params.md:238`
- Solid — `front/tanstack-router/path-params.md:253`
    - Defining Suffixes — `front/tanstack-router/path-params.md:270`
- React — `front/tanstack-router/path-params.md:276`
- Solid — `front/tanstack-router/path-params.md:290`
- React — `front/tanstack-router/path-params.md:310`
- Solid — `front/tanstack-router/path-params.md:324`
    - Combining Prefixes and Suffixes — `front/tanstack-router/path-params.md:340`
- React — `front/tanstack-router/path-params.md:346`
- Solid — `front/tanstack-router/path-params.md:360`
  - Optional Path Parameters — `front/tanstack-router/path-params.md:378`
    - Defining Optional Parameters — `front/tanstack-router/path-params.md:382`
    - How Optional Parameters Work — `front/tanstack-router/path-params.md:406`
    - Accessing Optional Parameters — `front/tanstack-router/path-params.md:416`
- React — `front/tanstack-router/path-params.md:422`
- Solid — `front/tanstack-router/path-params.md:432`
    - Optional Parameters in Loaders — `front/tanstack-router/path-params.md:448`
    - Optional Parameters in beforeLoad — `front/tanstack-router/path-params.md:461`
    - Advanced Optional Parameter Patterns — `front/tanstack-router/path-params.md:476`
      - With Prefix and Suffix — `front/tanstack-router/path-params.md:478`
- React — `front/tanstack-router/path-params.md:484`
- Solid — `front/tanstack-router/path-params.md:499`
      - All Optional Parameters — `front/tanstack-router/path-params.md:516`
- React — `front/tanstack-router/path-params.md:522`
- Solid — `front/tanstack-router/path-params.md:551`
      - Optional Parameters with Wildcards — `front/tanstack-router/path-params.md:582`
- React — `front/tanstack-router/path-params.md:588`
- Solid — `front/tanstack-router/path-params.md:610`
    - Navigating with Optional Parameters — `front/tanstack-router/path-params.md:633`
    - Type Safety with Optional Parameters — `front/tanstack-router/path-params.md:663`
- React — `front/tanstack-router/path-params.md:669`
- Solid — `front/tanstack-router/path-params.md:698`
  - Internationalization (i18n) with Optional Path Parameters — `front/tanstack-router/path-params.md:729`
    - Prefix-based i18n — `front/tanstack-router/path-params.md:733`
- React — `front/tanstack-router/path-params.md:739`
- Solid — `front/tanstack-router/path-params.md:772`
    - Complex i18n Patterns — `front/tanstack-router/path-params.md:814`
- React — `front/tanstack-router/path-params.md:820`
- Solid — `front/tanstack-router/path-params.md:862`
    - Language Navigation — `front/tanstack-router/path-params.md:914`
- React — `front/tanstack-router/path-params.md:920`
- Solid — `front/tanstack-router/path-params.md:952`
- React — `front/tanstack-router/path-params.md:989`
- Solid — `front/tanstack-router/path-params.md:1038`
    - Advanced i18n with Optional Parameters — `front/tanstack-router/path-params.md:1089`
- React — `front/tanstack-router/path-params.md:1095`
- Solid — `front/tanstack-router/path-params.md:1130`
    - SEO and Canonical URLs — `front/tanstack-router/path-params.md:1167`
- React — `front/tanstack-router/path-params.md:1173`
- Solid — `front/tanstack-router/path-params.md:1222`
    - Type Safety for i18n — `front/tanstack-router/path-params.md:1273`
- React — `front/tanstack-router/path-params.md:1279`
- Solid — `front/tanstack-router/path-params.md:1331`
  - Allowed Characters — `front/tanstack-router/path-params.md:1387`

## tanstack-router/preloading.md

  - Supported Preloading Strategies — `front/tanstack-router/preloading.md:9`
  - How long does preloaded data stay in memory? — `front/tanstack-router/preloading.md:21`
- React — `front/tanstack-router/preloading.md:41`
- Solid — `front/tanstack-router/preloading.md:52`
  - Preload Delay — `front/tanstack-router/preloading.md:67`
- React — `front/tanstack-router/preloading.md:73`
- Solid — `front/tanstack-router/preloading.md:84`
  - Built-in Preloading, Freshness, and Retention — `front/tanstack-router/preloading.md:99`
- React — `front/tanstack-router/preloading.md:114`
- Solid — `front/tanstack-router/preloading.md:125`
  - Preloading with External Libraries — `front/tanstack-router/preloading.md:162`
- React — `front/tanstack-router/preloading.md:177`
- Solid — `front/tanstack-router/preloading.md:188`
  - Preloading Manually — `front/tanstack-router/preloading.md:203`
- React — `front/tanstack-router/preloading.md:213`
- Solid — `front/tanstack-router/preloading.md:247`
- React — `front/tanstack-router/preloading.md:287`
- Solid — `front/tanstack-router/preloading.md:314`

## tanstack-router/router-context.md

  - Typed Router Context — `front/tanstack-router/router-context.md:18`
- React — `front/tanstack-router/router-context.md:24`
- Solid — `front/tanstack-router/router-context.md:51`
  - Passing the initial Router Context — `front/tanstack-router/router-context.md:83`
- React — `front/tanstack-router/router-context.md:92`
- Solid — `front/tanstack-router/router-context.md:109`
    - Invalidating the Router Context — `front/tanstack-router/router-context.md:128`
- React — `front/tanstack-router/router-context.md:134`
- Solid — `front/tanstack-router/router-context.md:154`
  - Using the Router Context — `front/tanstack-router/router-context.md:176`
    - How about an external data fetching library? — `front/tanstack-router/router-context.md:218`
- React — `front/tanstack-router/router-context.md:222`
- Solid — `front/tanstack-router/router-context.md:248`
- React — `front/tanstack-router/router-context.md:294`
  - How about using React Context/Hooks? — `front/tanstack-router/router-context.md:296`
  - Modifying the Router Context — `front/tanstack-router/router-context.md:383`
- React — `front/tanstack-router/router-context.md:389`
- Solid — `front/tanstack-router/router-context.md:445`
  - Processing Accumulated Route Context — `front/tanstack-router/router-context.md:503`

## tanstack-router/routing-file-based-routing.md

  - What is File-Based Routing? — `front/tanstack-router/routing-file-based-routing.md:9`
  - `/`s or `.`s? — `front/tanstack-router/routing-file-based-routing.md:20`
  - Directory Routes — `front/tanstack-router/routing-file-based-routing.md:24`
  - Flat Routes — `front/tanstack-router/routing-file-based-routing.md:56`
  - Mixed Flat and Directory Routes — `front/tanstack-router/routing-file-based-routing.md:83`
  - Getting started with File-Based Routing — `front/tanstack-router/routing-file-based-routing.md:110`
- React — `front/tanstack-router/routing-file-based-routing.md:118`
- Solid — `front/tanstack-router/routing-file-based-routing.md:125`

## tanstack-router/routing-file-naming-conventions.md

  - Dynamic Path Params — `front/tanstack-router/routing-file-naming-conventions.md:24`
  - Pathless Routes — `front/tanstack-router/routing-file-naming-conventions.md:35`

## tanstack-router/routing-route-trees.md

  - Route Trees — `front/tanstack-router/routing-route-trees.md:16`
  - Route Tree Configuration — `front/tanstack-router/routing-route-trees.md:59`

## tanstack-router/routing-routing-concepts.md

  - Anatomy of a Route — `front/tanstack-router/routing-routing-concepts.md:11`
- React — `front/tanstack-router/routing-routing-concepts.md:17`
- Solid — `front/tanstack-router/routing-routing-concepts.md:27`
  - The Root Route — `front/tanstack-router/routing-routing-concepts.md:47`
- React — `front/tanstack-router/routing-routing-concepts.md:66`
- Solid — `front/tanstack-router/routing-routing-concepts.md:84`
  - Basic Routes — `front/tanstack-router/routing-routing-concepts.md:106`
- React — `front/tanstack-router/routing-routing-concepts.md:114`
- Solid — `front/tanstack-router/routing-routing-concepts.md:128`
  - Index Routes — `front/tanstack-router/routing-routing-concepts.md:146`
- React — `front/tanstack-router/routing-routing-concepts.md:154`
- Solid — `front/tanstack-router/routing-routing-concepts.md:169`
  - Dynamic Route Segments — `front/tanstack-router/routing-routing-concepts.md:188`
- React — `front/tanstack-router/routing-routing-concepts.md:196`
- Solid — `front/tanstack-router/routing-routing-concepts.md:215`
  - Splat / Catch-All Routes — `front/tanstack-router/routing-routing-concepts.md:238`
  - Optional Path Parameters — `front/tanstack-router/routing-routing-concepts.md:254`
- React — `front/tanstack-router/routing-routing-concepts.md:260`
- Solid — `front/tanstack-router/routing-routing-concepts.md:277`
- React — `front/tanstack-router/routing-routing-concepts.md:302`
- Solid — `front/tanstack-router/routing-routing-concepts.md:313`
  - Layout Routes — `front/tanstack-router/routing-routing-concepts.md:330`
- React — `front/tanstack-router/routing-routing-concepts.md:356`
- Solid — `front/tanstack-router/routing-routing-concepts.md:375`
  - Pathless Layout Routes — `front/tanstack-router/routing-routing-concepts.md:427`
- React — `front/tanstack-router/routing-routing-concepts.md:452`
- Solid — `front/tanstack-router/routing-routing-concepts.md:471`
  - Non-Nested Routes — `front/tanstack-router/routing-routing-concepts.md:529`
  - Excluding Files and Folders from Routes — `front/tanstack-router/routing-routing-concepts.md:553`
- React — `front/tanstack-router/routing-routing-concepts.md:573`
- Solid — `front/tanstack-router/routing-routing-concepts.md:599`
  - Pathless Route Group Directories — `front/tanstack-router/routing-routing-concepts.md:629`

## tanstack-router/search-params.md

  - Why not just use `URLSearchParams`? — `front/tanstack-router/search-params.md:11`
  - Search Params, the "OG" State Manager — `front/tanstack-router/search-params.md:29`
  - JSON-first Search Params — `front/tanstack-router/search-params.md:42`
  - Validating and Typing Search Params — `front/tanstack-router/search-params.md:87`
    - Enter Validation + TypeScript! — `front/tanstack-router/search-params.md:91`
    - Validating Search Params — `front/tanstack-router/search-params.md:118`
      - Adapters — `front/tanstack-router/search-params.md:173`
    - Zod — `front/tanstack-router/search-params.md:199`
    - Valibot — `front/tanstack-router/search-params.md:288`
    - Arktype — `front/tanstack-router/search-params.md:312`
    - Effect/Schema — `front/tanstack-router/search-params.md:333`
  - Reading Search Params — `front/tanstack-router/search-params.md:371`
    - Using Search Params in Loaders — `front/tanstack-router/search-params.md:375`
    - Search Params are inherited from Parent Routes — `front/tanstack-router/search-params.md:379`
    - Search Params in Components — `front/tanstack-router/search-params.md:410`
    - Search Params outside of Route Components — `front/tanstack-router/search-params.md:429`
  - Writing Search Params — `front/tanstack-router/search-params.md:475`
    - `<Link search />` — `front/tanstack-router/search-params.md:479`
    - `useNavigate(), navigate({ search })` — `front/tanstack-router/search-params.md:538`
    - `router.navigate({ search })` — `front/tanstack-router/search-params.md:566`
    - `<Navigate search />` — `front/tanstack-router/search-params.md:570`
  - Transforming search with search middlewares — `front/tanstack-router/search-params.md:574`
- React — `front/tanstack-router/search-params.md:612`
- Solid — `front/tanstack-router/search-params.md:631`
- React — `front/tanstack-router/search-params.md:656`
- Solid — `front/tanstack-router/search-params.md:682`
- React — `front/tanstack-router/search-params.md:714`
- Solid — `front/tanstack-router/search-params.md:745`

## tanstack-router/type-safety.md

  - Route Definitions — `front/tanstack-router/type-safety.md:11`
    - File-based Routing — `front/tanstack-router/type-safety.md:13`
    - Code-based Routing — `front/tanstack-router/type-safety.md:17`
  - Exported Hooks, Components, and Utilities — `front/tanstack-router/type-safety.md:29`
- React — `front/tanstack-router/type-safety.md:35`
- Solid — `front/tanstack-router/type-safety.md:49`
  - Fixing the Component Context Problem — `front/tanstack-router/type-safety.md:67`
    - What if I don't know the route? What if it's a shared component? — `front/tanstack-router/type-safety.md:92`
    - What if I pass the wrong `from` path? — `front/tanstack-router/type-safety.md:96`
    - What if I don't know the route, or it's a shared component, and I can't pass `from`? — `front/tanstack-router/type-safety.md:100`
  - Router Context — `front/tanstack-router/type-safety.md:112`
  - Performance Recommendations — `front/tanstack-router/type-safety.md:136`
    - Only infer types you need — `front/tanstack-router/type-safety.md:140`
    - Narrow to relevant routes as much as you possibly can — `front/tanstack-router/type-safety.md:184`
    - Consider using the object syntax of `addChildren` — `front/tanstack-router/type-safety.md:218`
    - Avoid internal types without narrowing — `front/tanstack-router/type-safety.md:233`

## testing-library/api.md

  - `render` — `front/testing-library/api.md:48`
  - `render` Options — `front/testing-library/api.md:80`
    - `container` — `front/testing-library/api.md:85`
    - `baseElement` — `front/testing-library/api.md:103`
    - `hydrate` — `front/testing-library/api.md:109`
    - `legacyRoot` — `front/testing-library/api.md:116`
    - `onCaughtError` — `front/testing-library/api.md:131`
    - `onRecoverableError` — `front/testing-library/api.md:136`
    - `wrapper` — `front/testing-library/api.md:141`
    - `queries` — `front/testing-library/api.md:147`
    - `render` Options `reactStrictMode` — `front/testing-library/api.md:168`
  - `render` Result — `front/testing-library/api.md:173`
    - `...queries` — `front/testing-library/api.md:177`
    - `container` — `front/testing-library/api.md:192`
    - `baseElement` — `front/testing-library/api.md:211`
    - `debug` — `front/testing-library/api.md:224`
    - `rerender` — `front/testing-library/api.md:251`
    - `unmount` — `front/testing-library/api.md:270`
    - `asFragment` — `front/testing-library/api.md:287`
  - `cleanup` — `front/testing-library/api.md:319`
  - `act` — `front/testing-library/api.md:350`
  - `renderHook` — `front/testing-library/api.md:358`
  - `renderHook` Options — `front/testing-library/api.md:390`
    - `renderHook` Options `initialProps` — `front/testing-library/api.md:392`
    - `onCaughtError` — `front/testing-library/api.md:429`
    - `onRecoverableError` — `front/testing-library/api.md:434`
    - `renderHook` Options `wrapper` — `front/testing-library/api.md:439`
    - `renderHook` Options `reactStrictMode` — `front/testing-library/api.md:444`
  - `renderHook` Result — `front/testing-library/api.md:448`
    - `result` — `front/testing-library/api.md:452`
    - `rerender` — `front/testing-library/api.md:476`
    - `unmount` — `front/testing-library/api.md:489`
  - `configure` — `front/testing-library/api.md:501`
  - `configure` Options — `front/testing-library/api.md:514`
    - `reactStrictMode` — `front/testing-library/api.md:516`

## testing-library/cheatsheet.md

  - Queries — `front/testing-library/cheatsheet.md:34`
  - Async — `front/testing-library/cheatsheet.md:110`
  - Events — `front/testing-library/cheatsheet.md:120`
  - Other — `front/testing-library/cheatsheet.md:133`
  - Text Match Options — `front/testing-library/cheatsheet.md:148`

## testing-library/intro.md

  - Installation — `front/testing-library/intro.md:12`
    - With TypeScript — `front/testing-library/intro.md:21`
  - The problem — `front/testing-library/intro.md:32`
  - This solution — `front/testing-library/intro.md:42`
  - Tutorials — `front/testing-library/intro.md:81`

## typescript/basics.md

  - Static type-checking — `front/typescript/basics.md:76`
  - Non-exception Failures — `front/typescript/basics.md:100`
  - Types for Tooling — `front/typescript/basics.md:171`
  - `tsc`, the TypeScript compiler — `front/typescript/basics.md:201`
  - Emitting with Errors — `front/typescript/basics.md:271`
  - Explicit Types — `front/typescript/basics.md:294`
  - Erased Types — `front/typescript/basics.md:350`
  - Downleveling — `front/typescript/basics.md:376`
  - Strictness — `front/typescript/basics.md:411`
  - `noImplicitAny` — `front/typescript/basics.md:429`
  - `strictNullChecks` — `front/typescript/basics.md:438`

## typescript/boas-praticas-dos-and-donts.md

  - General Types — `front/typescript/boas-praticas-dos-and-donts.md:10`
    - `Number`, `String`, `Boolean`, `Symbol` and `Object` — `front/typescript/boas-praticas-dos-and-donts.md:12`
    - Generics — `front/typescript/boas-praticas-dos-and-donts.md:31`
    - any — `front/typescript/boas-praticas-dos-and-donts.md:36`
  - Callback Types — `front/typescript/boas-praticas-dos-and-donts.md:44`
    - Return Types of Callbacks — `front/typescript/boas-praticas-dos-and-donts.md:46`
    - Optional Parameters in Callbacks — `front/typescript/boas-praticas-dos-and-donts.md:77`
    - Overloads and Callbacks — `front/typescript/boas-praticas-dos-and-donts.md:102`
  - Function Overloads — `front/typescript/boas-praticas-dos-and-donts.md:128`
    - Ordering — `front/typescript/boas-praticas-dos-and-donts.md:130`
    - Use Optional Parameters — `front/typescript/boas-praticas-dos-and-donts.md:159`
    - Use Union Types — `front/typescript/boas-praticas-dos-and-donts.md:208`

## typescript/conditional-types.md

    - Conditional Type Constraints — `front/typescript/conditional-types.md:111`
    - Inferring Within Conditional Types — `front/typescript/conditional-types.md:177`
  - Distributive Conditional Types — `front/typescript/conditional-types.md:221`

## typescript/everyday-types.md

  - The primitives: `string`, `number`, and `boolean` — `front/typescript/everyday-types.md:19`
  - Arrays — `front/typescript/everyday-types.md:31`
  - `any` — `front/typescript/everyday-types.md:39`
    - `noImplicitAny` — `front/typescript/everyday-types.md:59`
  - Type Annotations on Variables — `front/typescript/everyday-types.md:66`
  - Functions — `front/typescript/everyday-types.md:90`
    - Parameter Type Annotations — `front/typescript/everyday-types.md:95`
    - Return Type Annotations — `front/typescript/everyday-types.md:120`
      - Functions Which Return Promises — `front/typescript/everyday-types.md:136`
    - Anonymous Functions — `front/typescript/everyday-types.md:146`
  - Object Types — `front/typescript/everyday-types.md:175`
    - Optional Properties — `front/typescript/everyday-types.md:199`
  - Union Types — `front/typescript/everyday-types.md:231`
    - Defining a Union Type — `front/typescript/everyday-types.md:236`
    - Working with Union Types — `front/typescript/everyday-types.md:269`
  - Type Aliases — `front/typescript/everyday-types.md:334`
  - Interfaces — `front/typescript/everyday-types.md:385`
    - Differences Between Type Aliases and Interfaces — `front/typescript/everyday-types.md:407`
  - Type Assertions — `front/typescript/everyday-types.md:490`
  - Literal Types — `front/typescript/everyday-types.md:531`
    - Literal Inference — `front/typescript/everyday-types.md:603`
  - `null` and `undefined` — `front/typescript/everyday-types.md:659`
    - `strictNullChecks` off — `front/typescript/everyday-types.md:665`
    - `strictNullChecks` on — `front/typescript/everyday-types.md:671`
    - Non-null Assertion Operator (Postfix `!`) — `front/typescript/everyday-types.md:686`
  - Enums — `front/typescript/everyday-types.md:700`
  - Less Common Primitives — `front/typescript/everyday-types.md:704`
      - `bigint` — `front/typescript/everyday-types.md:709`
      - `symbol` — `front/typescript/everyday-types.md:725`

## typescript/generics.md

  - Hello World of Generics — `front/typescript/generics.md:16`
  - Working with Generic Type Variables — `front/typescript/generics.md:86`
  - Generic Types — `front/typescript/generics.md:139`
  - Generic Classes — `front/typescript/generics.md:213`
  - Generic Constraints — `front/typescript/generics.md:256`
  - Using Type Parameters in Generic Constraints — `front/typescript/generics.md:318`
  - Using Class Types in Generics — `front/typescript/generics.md:336`
  - Generic Parameter Defaults — `front/typescript/generics.md:381`
  - Variance Annotations — `front/typescript/generics.md:432`

## typescript/keyof-type-operator.md

  - The `keyof` type operator — `front/typescript/keyof-type-operator.md:10`

## typescript/mapped-types.md

    - Mapping Modifiers — `front/typescript/mapped-types.md:51`
  - Key Remapping via `as` — `front/typescript/mapped-types.md:88`
    - Further Exploration — `front/typescript/mapped-types.md:146`

## typescript/modules.md

  - How JavaScript Modules are Defined — `front/typescript/modules.md:17`
  - Non-modules — `front/typescript/modules.md:27`
  - Modules in TypeScript — `front/typescript/modules.md:43`
    - ES Module Syntax — `front/typescript/modules.md:58`
    - Additional Import Syntax — `front/typescript/modules.md:119`
      - TypeScript Specific ES Module Syntax — `front/typescript/modules.md:186`
      - ES Module Syntax with CommonJS Behavior — `front/typescript/modules.md:245`
  - CommonJS Syntax — `front/typescript/modules.md:259`
      - Exporting — `front/typescript/modules.md:263`
    - CommonJS and ES Modules interop — `front/typescript/modules.md:331`
  - TypeScript's Module Resolution Options — `front/typescript/modules.md:335`
  - TypeScript's Module Output Options — `front/typescript/modules.md:346`
      - `ES2020` — `front/typescript/modules.md:370`
      - `CommonJS` — `front/typescript/modules.md:381`
      - `UMD` — `front/typescript/modules.md:392`
  - TypeScript namespaces — `front/typescript/modules.md:407`

## typescript/more-on-functions.md

  - Function Type Expressions — `front/typescript/more-on-functions.md:14`
  - Call Signatures — `front/typescript/more-on-functions.md:45`
  - Construct Signatures — `front/typescript/more-on-functions.md:70`
  - Generic Functions — `front/typescript/more-on-functions.md:111`
    - Inference — `front/typescript/more-on-functions.md:148`
    - Constraints — `front/typescript/more-on-functions.md:169`
    - Working with Constrained Values — `front/typescript/more-on-functions.md:209`
    - Specifying Type Arguments — `front/typescript/more-on-functions.md:244`
    - Guidelines for Writing Good Generic Functions — `front/typescript/more-on-functions.md:272`
      - Push Type Parameters Down — `front/typescript/more-on-functions.md:277`
      - Use Fewer Type Parameters — `front/typescript/more-on-functions.md:301`
      - Type Parameters Should Appear Twice — `front/typescript/more-on-functions.md:324`
  - Optional Parameters — `front/typescript/more-on-functions.md:350`
    - Optional Parameters in Callbacks — `front/typescript/more-on-functions.md:394`
  - Function Overloads — `front/typescript/more-on-functions.md:453`
    - Overload Signatures and the Implementation Signature — `front/typescript/more-on-functions.md:484`
    - Writing Good Overloads — `front/typescript/more-on-functions.md:525`
  - Declaring `this` in a Function — `front/typescript/more-on-functions.md:566`
  - Other Types to Know About — `front/typescript/more-on-functions.md:618`
    - `void` — `front/typescript/more-on-functions.md:623`
    - `object` — `front/typescript/more-on-functions.md:641`
    - `unknown` — `front/typescript/more-on-functions.md:652`
    - `never` — `front/typescript/more-on-functions.md:682`
    - `Function` — `front/typescript/more-on-functions.md:709`
  - Rest Parameters and Arguments — `front/typescript/more-on-functions.md:724`
    - Rest Parameters — `front/typescript/more-on-functions.md:733`
    - Rest Arguments — `front/typescript/more-on-functions.md:749`
  - Parameter Destructuring — `front/typescript/more-on-functions.md:784`
  - Assignability of Functions — `front/typescript/more-on-functions.md:820`
    - Return type `void` — `front/typescript/more-on-functions.md:822`

## typescript/narrowing.md

  - `typeof` type guards — `front/typescript/narrowing.md:67`
  - Truthiness narrowing — `front/typescript/narrowing.md:111`
  - Equality narrowing — `front/typescript/narrowing.md:210`
  - The `in` operator narrowing — `front/typescript/narrowing.md:276`
  - `instanceof` narrowing — `front/typescript/narrowing.md:316`
  - Assignments — `front/typescript/narrowing.md:335`
  - Control flow analysis — `front/typescript/narrowing.md:372`
  - Using type predicates — `front/typescript/narrowing.md:418`
  - Assertion functions — `front/typescript/narrowing.md:484`
- Discriminated unions — `front/typescript/narrowing.md:488`
- The `never` type — `front/typescript/narrowing.md:706`
- Exhaustiveness checking — `front/typescript/narrowing.md:711`

## typescript/novidades-5.5.md

  - Inferred Type Predicates — `front/typescript/novidades-5.5.md:10`
  - Control Flow Narrowing for Constant Indexed Accesses — `front/typescript/novidades-5.5.md:172`
  - The JSDoc `@import` Tag — `front/typescript/novidades-5.5.md:188`
  - Regular Expression Syntax Checking — `front/typescript/novidades-5.5.md:285`
  - Support for New ECMAScript `Set` Methods — `front/typescript/novidades-5.5.md:338`
  - Isolated Declarations — `front/typescript/novidades-5.5.md:455`
    - Use-case: Faster Declaration Emit Tools — `front/typescript/novidades-5.5.md:467`
    - Use-case: Parallel Declaration Emit and Parallel Checking — `front/typescript/novidades-5.5.md:494`
    - Solution: Explicit Types! — `front/typescript/novidades-5.5.md:514`
    - Why are errors desirable? — `front/typescript/novidades-5.5.md:556`
    - Using `isolatedDeclarations` — `front/typescript/novidades-5.5.md:597`
    - Credit — `front/typescript/novidades-5.5.md:618`
  - The `${configDir}` Template Variable for Configuration Files — `front/typescript/novidades-5.5.md:627`
  - Consulting `package.json` Dependencies for Declaration File Generation — `front/typescript/novidades-5.5.md:690`
  - Editor and Watch-Mode Reliability Improvements — `front/typescript/novidades-5.5.md:705`
    - Correctly Refresh Editor Errors in Configuration Files — `front/typescript/novidades-5.5.md:710`
    - Better Handling for Deletes Followed by Immediate Writes — `front/typescript/novidades-5.5.md:719`
    - Symlinks are Tracked in Failed Resolutions — `front/typescript/novidades-5.5.md:731`
    - Project References Contribute to Auto-Imports — `front/typescript/novidades-5.5.md:739`
  - Performance and Size Optimizations — `front/typescript/novidades-5.5.md:746`
    - Monomorphized Objects in Language Service and Public API — `front/typescript/novidades-5.5.md:748`
    - Monomorphized Control Flow Nodes — `front/typescript/novidades-5.5.md:766`
    - Optimizations on our Control Flow Graph — `front/typescript/novidades-5.5.md:773`
    - Skipped Checking in `transpileModule` and `transpileDeclaration` — `front/typescript/novidades-5.5.md:783`
    - TypeScript Package Size Reduction — `front/typescript/novidades-5.5.md:794`
    - Node Reuse in Declaration Emit — `front/typescript/novidades-5.5.md:800`
    - Caching Contextual Types from Discriminated Unions — `front/typescript/novidades-5.5.md:838`
  - Easier API Consumption from ECMAScript Modules — `front/typescript/novidades-5.5.md:846`
  - The `transpileDeclaration` API — `front/typescript/novidades-5.5.md:871`
  - Notable Behavioral Changes — `front/typescript/novidades-5.5.md:885`
    - Disabling Features Deprecated in TypeScript 5.0 — `front/typescript/novidades-5.5.md:891`
    - `lib.d.ts` Changes — `front/typescript/novidades-5.5.md:916`
    - Stricter Parsing for Decorators — `front/typescript/novidades-5.5.md:921`
    - `undefined` is No Longer a Definable Type Name — `front/typescript/novidades-5.5.md:947`
    - Simplified Reference Directive Declaration Emit — `front/typescript/novidades-5.5.md:982`

## typescript/novidades-5.6.md

  - Disallowed Nullish and Truthy Checks — `front/typescript/novidades-5.6.md:10`
  - Iterator Helper Methods — `front/typescript/novidades-5.6.md:120`
  - Strict Builtin Iterator Checks (and `--strictBuiltinIteratorReturn`) — `front/typescript/novidades-5.6.md:214`
  - Support for Arbitrary Module Identifiers — `front/typescript/novidades-5.6.md:328`
  - The `--noUncheckedSideEffectImports` Option — `front/typescript/novidades-5.6.md:359`
  - The `--noCheck` Option — `front/typescript/novidades-5.6.md:412`
  - Allow `--build` with Intermediate Errors — `front/typescript/novidades-5.6.md:435`
  - Region-Prioritized Diagnostics in Editors — `front/typescript/novidades-5.6.md:460`
  - Granular Commit Characters — `front/typescript/novidades-5.6.md:484`
  - Exclude Patterns for Auto-Imports — `front/typescript/novidades-5.6.md:515`
  - Notable Behavioral Changes — `front/typescript/novidades-5.6.md:565`
    - `lib.d.ts` — `front/typescript/novidades-5.6.md:571`
    - `.tsbuildinfo` is Always Written — `front/typescript/novidades-5.6.md:576`
    - Respecting File Extensions and `package.json` from within `node_modules` — `front/typescript/novidades-5.6.md:582`
    - Correct `override` Checks on Computed Properties — `front/typescript/novidades-5.6.md:625`

## typescript/novidades-5.7.md

  - Checks for Never-Initialized Variables — `front/typescript/novidades-5.7.md:10`
  - Path Rewriting for Relative Paths — `front/typescript/novidades-5.7.md:67`
  - Support for `--target es2024` and `--lib es2024` — `front/typescript/novidades-5.7.md:195`
  - Searching Ancestor Configuration Files for Project Ownership — `front/typescript/novidades-5.7.md:216`
  - Faster Project Ownership Checks in Editors for Composite Projects — `front/typescript/novidades-5.7.md:291`
    - Validated JSON Imports in `--module nodenext` — `front/typescript/novidades-5.7.md:354`
  - Support for V8 Compile Caching in Node.js — `front/typescript/novidades-5.7.md:390`
  - Notable Behavioral Changes — `front/typescript/novidades-5.7.md:414`
    - `lib.d.ts` — `front/typescript/novidades-5.7.md:420`
    - `TypedArray`s Are Now Generic Over `ArrayBufferLike` — `front/typescript/novidades-5.7.md:425`
    - Creating Index Signatures from Non-Literal Method Names in Classes — `front/typescript/novidades-5.7.md:451`
    - More Implicit `any` Errors on Functions Returning `null` and `undefined` — `front/typescript/novidades-5.7.md:486`

## typescript/novidades-5.8.md

  - Granular Checks for Branches in Return Expressions — `front/typescript/novidades-5.8.md:10`
  - Support for `require()` of ECMAScript Modules in `--module nodenext` — `front/typescript/novidades-5.8.md:51`
  - `--module node18` — `front/typescript/novidades-5.8.md:77`
  - The `--erasableSyntaxOnly` Option — `front/typescript/novidades-5.8.md:88`
  - The `--libReplacement` Flag — `front/typescript/novidades-5.8.md:150`
  - Preserved Computed Property Names in Declaration Files — `front/typescript/novidades-5.8.md:175`
  - Optimizations on Program Loads and Updates — `front/typescript/novidades-5.8.md:220`
  - Notable Behavioral Changes — `front/typescript/novidades-5.8.md:234`
    - `lib.d.ts` — `front/typescript/novidades-5.8.md:240`
    - Restrictions on Import Assertions Under `--module nodenext` — `front/typescript/novidades-5.8.md:245`

## typescript/novidades-5.9.md

  - Minimal and Updated `tsc --init` — `front/typescript/novidades-5.9.md:11`
  - Support for `import defer` — `front/typescript/novidades-5.9.md:80`
  - Support for `--module node20` — `front/typescript/novidades-5.9.md:147`
  - Summary Descriptions in DOM APIs — `front/typescript/novidades-5.9.md:159`
  - Expandable Hovers (Preview) — `front/typescript/novidades-5.9.md:166`
  - Configurable Maximum Hover Length — `front/typescript/novidades-5.9.md:192`
  - Optimizations — `front/typescript/novidades-5.9.md:202`
    - Cache Instantiations on Mappers — `front/typescript/novidades-5.9.md:204`
    - Avoiding Closure Creation in `fileOrDirectoryExistsUsingSource` — `front/typescript/novidades-5.9.md:211`
  - Notable Behavioral Changes — `front/typescript/novidades-5.9.md:218`
    - `lib.d.ts` Changes — `front/typescript/novidades-5.9.md:220`
  - Type Argument Inference Changes — `front/typescript/novidades-5.9.md:252`

## typescript/object-types.md

  - Quick Reference — `front/typescript/object-types.md:52`
  - Property Modifiers — `front/typescript/object-types.md:56`
    - Optional Properties — `front/typescript/object-types.md:60`
    - `readonly` Properties — `front/typescript/object-types.md:181`
    - Index Signatures — `front/typescript/object-types.md:255`
  - Excess Property Checks — `front/typescript/object-types.md:343`
  - Extending Types — `front/typescript/object-types.md:471`
  - Intersection Types — `front/typescript/object-types.md:542`
  - Interface Extension vs. Intersection — `front/typescript/object-types.md:583`
  - Generic Object Types — `front/typescript/object-types.md:624`
    - The `Array` Type — `front/typescript/object-types.md:800`
    - The `ReadonlyArray` Type — `front/typescript/object-types.md:852`
    - Tuple Types — `front/typescript/object-types.md:910`
    - `readonly` Tuple Types — `front/typescript/object-types.md:1066`
    - Method Syntax — `front/typescript/object-types.md:1107`
    - Call Signatures — `front/typescript/object-types.md:1109`
    - Construct Signatures — `front/typescript/object-types.md:1111`
    - Index Signatures --> — `front/typescript/object-types.md:1113`

## typescript/template-literal-types.md

    - String Unions in Types — `front/typescript/template-literal-types.md:47`
    - Inference with Template Literals — `front/typescript/template-literal-types.md:129`
  - Intrinsic String Manipulation Types — `front/typescript/template-literal-types.md:178`
    - `Uppercase<StringType>` — `front/typescript/template-literal-types.md:182`
    - `Lowercase<StringType>` — `front/typescript/template-literal-types.md:198`
    - `Capitalize<StringType>` — `front/typescript/template-literal-types.md:214`
    - `Uncapitalize<StringType>` — `front/typescript/template-literal-types.md:226`

## typescript/typeof-type-operator.md

  - The `typeof` type operator — `front/typescript/typeof-type-operator.md:10`
    - Limitations — `front/typescript/typeof-type-operator.md:58`

## typescript/understanding-errors.md

- Understanding Errors — `front/typescript/understanding-errors.md:10`
  - Terminology — `front/typescript/understanding-errors.md:15`
      - _assignable to_ — `front/typescript/understanding-errors.md:19`
  - Examples — `front/typescript/understanding-errors.md:31`
    - Error Elaborations — `front/typescript/understanding-errors.md:35`
    - Extra Properties — `front/typescript/understanding-errors.md:58`
    - Union Assignments — `front/typescript/understanding-errors.md:66`

## typescript/utility-types.md

  - `Awaited<Type>` — `front/typescript/utility-types.md:13`
  - `Partial<Type>` — `front/typescript/utility-types.md:39`
  - `Required<Type>` — `front/typescript/utility-types.md:72`
  - `Readonly<Type>` — `front/typescript/utility-types.md:97`
  - `Record<Keys, Type>` — `front/typescript/utility-types.md:131`
  - `Pick<Type, Keys>` — `front/typescript/utility-types.md:162`
  - `Omit<Type, Keys>` — `front/typescript/utility-types.md:193`
  - `Exclude<UnionType, ExcludedMembers>` — `front/typescript/utility-types.md:236`
  - `Extract<Type, Union>` — `front/typescript/utility-types.md:266`
  - `NonNullable<Type>` — `front/typescript/utility-types.md:294`
  - `Parameters<Type>` — `front/typescript/utility-types.md:314`
  - `ConstructorParameters<Type>` — `front/typescript/utility-types.md:351`
  - `ReturnType<Type>` — `front/typescript/utility-types.md:385`
  - `InstanceType<Type>` — `front/typescript/utility-types.md:424`
  - `NoInfer<Type>` — `front/typescript/utility-types.md:457`
  - `ThisParameterType<Type>` — `front/typescript/utility-types.md:483`
  - `OmitThisParameter<Type>` — `front/typescript/utility-types.md:506`
  - `ThisType<Type>` — `front/typescript/utility-types.md:529`
  - Intrinsic String Manipulation Types — `front/typescript/utility-types.md:574`
    - `Uppercase<StringType>` — `front/typescript/utility-types.md:576`
    - `Lowercase<StringType>` — `front/typescript/utility-types.md:578`
    - `Capitalize<StringType>` — `front/typescript/utility-types.md:580`
    - `Uncapitalize<StringType>` — `front/typescript/utility-types.md:582`

## vitest/common-errors.md

- Common Errors — `front/vitest/common-errors.md:7`
  - Cannot find module './relative-path' — `front/vitest/common-errors.md:9`
  - Failed to Terminate Worker — `front/vitest/common-errors.md:48`
  - Project Working Directory Does Not Change — `front/vitest/common-errors.md:54`
  - Custom package conditions are not resolved — `front/vitest/common-errors.md:79`
  - Segfaults and Native Code Errors — `front/vitest/common-errors.md:127`
  - Time Zone Does Not Change in Worker Threads — `front/vitest/common-errors.md:156`
  - Unhandled Promise Rejection — `front/vitest/common-errors.md:191`
    - Fix — `front/vitest/common-errors.md:217`
  - Package fails to load in Vitest but works in your app — `front/vitest/common-errors.md:235`
  - CommonJS source code is not fully supported — `front/vitest/common-errors.md:287`

## vitest/features.md

- Features — `front/vitest/features.md:8`
  - Shared Config between Test, Dev and Build — `front/vitest/features.md:23`
  - Watch Mode — `front/vitest/features.md:29`
  - Common Web Idioms Out-Of-The-Box — `front/vitest/features.md:41`
  - Threads — `front/vitest/features.md:45`
  - Test Filtering — `front/vitest/features.md:52`
  - Running Tests Concurrently — `front/vitest/features.md:58`
  - Snapshot — `front/vitest/features.md:92`
  - Chai and Jest `expect` Compatibility — `front/vitest/features.md:107`
  - Mocking — `front/vitest/features.md:113`
  - Coverage — `front/vitest/features.md:162`
  - In-Source Testing — `front/vitest/features.md:177`
  - Benchmarking {#benchmarking} — `front/vitest/features.md:202`
  - Type Testing <Experimental /> {#type-testing} — `front/vitest/features.md:232`
  - Sharding — `front/vitest/features.md:249`
  - Environment Variables — `front/vitest/features.md:262`
  - Unhandled Errors — `front/vitest/features.md:278`

## vitest/mocking.md

- Mocking — `front/vitest/mocking.md:8`
  - Cheat Sheet — `front/vitest/mocking.md:35`
    - Mock exported variables — `front/vitest/mocking.md:39`
    - Mock an exported function — `front/vitest/mocking.md:55`
    - Mock an exported class implementation — `front/vitest/mocking.md:87`
    - Spy on an object returned from a function — `front/vitest/mocking.md:120`
    - Mock part of a module — `front/vitest/mocking.md:160`
    - Mock the current date — `front/vitest/mocking.md:180`
    - Mock a global variable — `front/vitest/mocking.md:197`
    - Mock `import.meta.env` — `front/vitest/mocking.md:206`

## vitest/test-context.md

- Test Context — `front/vitest/test-context.md:8`
  - Usage — `front/vitest/test-context.md:12`
  - Built-in Test Context — `front/vitest/test-context.md:25`
    - `task` — `front/vitest/test-context.md:27`
    - `expect` — `front/vitest/test-context.md:31`
    - `skip` — `front/vitest/test-context.md:57`
    - `annotate` <Version>3.2.0</Version> {#annotate} — `front/vitest/test-context.md:84`
    - `signal` <Version>3.2.0</Version> {#signal} — `front/vitest/test-context.md:107`
    - `bench` <Version>5.0.0</Version> {#bench} — `front/vitest/test-context.md:122`
    - `onTestFailed` — `front/vitest/test-context.md:145`
    - `onTestFinished` — `front/vitest/test-context.md:149`
  - Extend Test Context — `front/vitest/test-context.md:153`
    - Builder Pattern <Version>4.1.0</Version> {#builder-pattern} — `front/vitest/test-context.md:159`
      - Setup and Cleanup with `onCleanup` — `front/vitest/test-context.md:191`
      - Fixture Options — `front/vitest/test-context.md:270`
      - Accessing Other Fixtures — `front/vitest/test-context.md:306`
      - Object Syntax (Playwright-Compatible) — `front/vitest/test-context.md:323`
      - Tuple Syntax for Options — `front/vitest/test-context.md:392`
    - Fixture Initialization — `front/vitest/test-context.md:424`
    - Extending Extended Tests — `front/vitest/test-context.md:463`
    - Mixing Both Syntaxes — `front/vitest/test-context.md:490`
    - Fixture Scopes <Version>3.2.0</Version> {#fixture-scopes} — `front/vitest/test-context.md:507`
      - Test Scope (Default) — `front/vitest/test-context.md:535`
      - File Scope — `front/vitest/test-context.md:565`
      - Worker Scope — `front/vitest/test-context.md:586`
      - Scope Hierarchy — `front/vitest/test-context.md:603`
      - Type-Safe Scope Access <Version>3.2.0</Version> {#type-safe-scope-access} — `front/vitest/test-context.md:636`
    - Default Fixture (Injected) — `front/vitest/test-context.md:668`
    - Overriding Fixture Values <Version>4.1.0</Version> {#overriding-fixture-values} — `front/vitest/test-context.md:721`
      - Builder Pattern (Recommended) — `front/vitest/test-context.md:729`
      - Chaining Multiple Overrides — `front/vitest/test-context.md:764`
      - Object Syntax — `front/vitest/test-context.md:783`
      - With Cleanup — `front/vitest/test-context.md:799`
      - Nested Scopes — `front/vitest/test-context.md:817`
    - Type-Safe Hooks — `front/vitest/test-context.md:851`
      - Suite-Level Hooks with Fixtures <Version>4.1.0</Version> {#suite-level-hooks} — `front/vitest/test-context.md:869`

## vitest/testing-types.md

- Testing Types — `front/vitest/testing-types.md:7`
  - Reading Errors — `front/vitest/testing-types.md:46`
