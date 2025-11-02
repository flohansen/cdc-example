export type User = {
  name: string;
};

export type UserServiceParams = {
  url: string;
};

export default class UserService {
  private baseUrl: string;

  constructor(params: UserServiceParams) {
    this.baseUrl = params.url;
  }

  public async getAllUsers(): Promise<User[]> {
    const res = await fetch(`${this.baseUrl}/users`, {
      method: 'GET',
      headers: {
        'Accept': 'application/json',
      },
    });

    const users: User[] = await res.json();
    return users;
  }
}
