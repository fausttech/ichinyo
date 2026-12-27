local image = 'hello-world';
local version = 'latest';

{
  name: 'Ichinyo CI Demo',
  kind: 'os',
  jobs: [
    {
      name: 'Step A',
      kind: 'os',  // you can overwrite a step
      commands: [
        'echo Hello Friend.',
      ],
    },
    {
      name: 'Step B',
      kind: 'docker',  // this changes to docker runtime
      image: 'hello-world:latest',
      commands: [
      ],
    },
  ],
}
