#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <sqlite3.h>

struct Date
{
    int month, day, year;
};

// all fields for each record of an account
struct Record
{
    int userId;
    char name[100];
    char country[100];
    char phone[20];
    char accountType[10];
    int accountNbr;
    double amount;
    struct Date deposit;
    struct Date withdraw;
};

struct User
{
    int id;
    char name[50];
    char password[100];
};

// authentication functions
void loginMenu(char a[50], char pass[50]);
int registerMenu(struct User *u, sqlite3 *db);
const char *getPassword(struct User *u, sqlite3 *db);
int verifyPassword(const char *password, const char *stored);
int hashPassword(const char *password, char *output);

// system functions
void createNewAcc(struct User u, sqlite3 *db);
int mainMenu(struct User u, sqlite3 *db);
void checkAllAccounts(struct User u, sqlite3 *db);
void updateAccountInfo(struct User u, sqlite3 *db);
void checkAccountDetails(struct User u, sqlite3 *db);
void makeTransaction(struct User u, sqlite3 *db);
void removeAccount(struct User u, sqlite3 *db);
int findUserId(char username[50], sqlite3 *db);
void transferOwnership(struct User u, sqlite3 *db);

// sqlite3 database functions
int openDatabase(sqlite3 **db);
int createUsersTable(sqlite3 *db);
int insertUser(sqlite3 *db, struct User u);
int insertAccount(sqlite3 *db, struct Record r);
int createAccountsTable(sqlite3 *db);
int accountExists(sqlite3 *db, int userId, int accountNbr);
int usernameExists(sqlite3 *db, char username[50]);
void displayAccounts(sqlite3 *db, struct User u);
