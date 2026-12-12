#include "header.h"
sqlite3 *db;
void closeDatabase(void)
{
    if (db != NULL)
    {
        sqlite3_close(db);
    }
}

int mainMenu(struct User u, sqlite3 *db)
{
    int option;
    system("clear");
    printf("\n\n\t\t\033[1;36m============== ATM ==============\033[0m\n");
    printf("\n\t\t\033[1;33mWelcome! Please choose an option:\033[0m\n");
    printf("\n\t\t\033[1;34m+--------------------------------+\033[0m\n");
    printf("\t\t\033[1;36m|  [1] Create a new account       |\033[0m\n");
    printf("\t\t\033[1;36m|  [2] Update account information |\033[0m\n");
    printf("\t\t\033[1;36m|  [3] Check account details      |\033[0m\n");
    printf("\t\t\033[1;36m|  [4] List owned accounts        |\033[0m\n");
    printf("\t\t\033[1;36m|  [5] Make a transaction         |\033[0m\n");
    printf("\t\t\033[1;36m|  [6] Remove an account          |\033[0m\n");
    printf("\t\t\033[1;36m|  [7] Transfer ownership         |\033[0m\n");
    printf("\t\t\033[1;36m|  [8] Exit                       |\033[0m\n");
    printf("\t\t\033[1;34m+--------------------------------+\033[0m\n");
    printf("\n\t\t\033[1;33mSelect an option: \033[0m");
    scanf("%d", &option);

    switch (option)
    {
    case 1:
        createNewAcc(u, db);
        break;

    case 2:
        updateAccountInfo(u, db);
        break;

    case 3:
        checkAccountDetails(u, db);
        break;

    case 4:
        checkAllAccounts(u, db);
        break;

    case 5:
        makeTransaction(u, db);
        break;

    case 6:
        removeAccount(u, db);
        break;

    case 7:
        transferOwnership(u, db);
        break;

    case 8:
        return 0;

    default:
        printf("\033[1;31mInvalid operation!\033[0m\n");
    }
}

void initMenu(struct User *u, sqlite3 *db)
{
    int r = 0;
    int option;
    system("clear");

    printf("\n\n\t\t\033[1;36m============== ATM ==============\033[0m\n");
    printf("\n\t\t\033[1;33mWelcome! Please choose an option:\033[0m\n");
    printf("\n\t\t\033[1;34m+----------------------+\033[0m\n");
    printf("\t\t\033[1;36m|  [1] Login           |\033[0m\n");
    printf("\t\t\033[1;36m|  [2] Register        |\033[0m\n");
    printf("\t\t\033[1;36m|  [3] Exit            |\033[0m\n");
    printf("\t\t\033[1;34m+----------------------+\033[0m\n");
    while (!r)
    {
        printf("\n\t\t\033[1;33mSelect an option: \033[0m");
        scanf("%d", &option);
        switch (option)
        {
        case 1:
            loginMenu(u->name, u->password);
            if (verifyPassword(u->password, getPassword(u, db)))

            {
                system("clear");
            }
            else
            {
                printf("\n\t\t\033[1;31mWrong username or password!\033[0m\n");
                exit(1);
            }
            r = 1;
            break;
        case 2:

            r = registerMenu(u, db);
            break;

        case 3:
            exit(0);
            break;
        default:
            printf("\033[1;31mInsert a valid operation!\033[0m\n");
        }
    }
}

int main()
{
    struct User u;

    if (!openDatabase(&db))
    {
        return 1;
    }
    if (!createUsersTable(db))
    {
        sqlite3_close(db);
        return 1;
    }
    if (!createAccountsTable(db))
    {
        sqlite3_close(db);
        return 1;
    }
    atexit(closeDatabase);

    initMenu(&u, db);
    mainMenu(u, db);
    return 0;
}