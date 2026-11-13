// Lint do frontend. O objetivo é barrar o que quebra a tela em produção e que o
// build do Vite deixa passar: identificador indefinido (o bug A3 do review E2E,
// `relativeDate is not defined` no Histórico do plano), componente JSX não
// importado e uso errado de hooks. Estilo fica fora: não é papel deste lint.
import js from '@eslint/js'
import globals from 'globals'
import react from 'eslint-plugin-react'
import reactHooks from 'eslint-plugin-react-hooks'

export default [
  { ignores: ['dist/**', 'node_modules/**'] },
  {
    files: ['src/**/*.{js,jsx}'],
    languageOptions: {
      ecmaVersion: 2022,
      sourceType: 'module',
      parserOptions: { ecmaFeatures: { jsx: true } },
      globals: { ...globals.browser },
    },
    settings: { react: { version: 'detect' } },
    plugins: { react, 'react-hooks': reactHooks },
    rules: {
      ...js.configs.recommended.rules,

      // Quebram em produção: erro.
      'no-undef': 'error',
      'react/jsx-no-undef': 'error',
      'react-hooks/rules-of-hooks': 'error',

      // Sem estas, todo import usado só em JSX vira "não usado".
      'react/jsx-uses-vars': 'error',
      'react/jsx-uses-react': 'off',

      // Sinal útil, mas não bloqueia o CI.
      'no-unused-vars': ['warn', { argsIgnorePattern: '^_', varsIgnorePattern: '^_' }],
      'react-hooks/exhaustive-deps': 'warn',
      'no-empty': ['warn', { allowEmptyCatch: true }],
    },
  },
  {
    // Testes rodam no node:test, fora do navegador.
    files: ['src/**/*.test.js'],
    languageOptions: { globals: { ...globals.node } },
  },
]
