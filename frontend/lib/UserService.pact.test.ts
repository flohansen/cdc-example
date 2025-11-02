import path from 'path';
import UserService from './UserService';
import { Pact, SpecificationVersion } from '@pact-foundation/pact';

describe('GET /users', () => {
  const provider = new Pact({
    dir: path.resolve(process.cwd(), '..', 'pacts'),
    spec: SpecificationVersion.SPECIFICATION_VERSION_V4,
    consumer: 'Frontend',
    provider: 'UserService',
    logLevel: 'debug',
  });

  it('should return 200 OK and users list', async () => {
    const expectedUsers = [
      {
        name: 'Test User',
      },
    ];

    // Arrange
    await provider
      .addInteraction()
      .given('A list of users')
      .uponReceiving('users')
      .withRequest('GET', '/users', (builder) => {
        builder.headers({ Accept: 'application/json' });
      })
      .willRespondWith(200, (builder) => {
        builder.headers({ 'Content-Type': 'application/json'});
        builder.jsonBody(expectedUsers);
      })
      .executeTest(async (mockserver) => {
        // Act
        const userService = new UserService({ url: mockserver.url });
        const users = await userService.getAllUsers();

        // Assert
        expect(users).toEqual(expectedUsers);
        return users;
      });
  });
});
