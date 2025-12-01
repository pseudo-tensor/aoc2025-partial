#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "rotations.h"

int main()
{
	int dial = 50;
	char str[CSIZE];
	char numstr[CSIZE-1];
	int move;
	char dir;
	int password = 0;
	for (int i = 0; i < FSIZE; i++)
	{
		strcpy(str, strs[i]);
		dir = str[0];
		for (int j = 1; j < CSIZE-1; j++)
		{
			numstr[j-1] = str[j];
		}
		move = atoi(numstr);

		dial = dial + ((dir == 'L')? -1*move : move);
		if (dial < 0) dial += DIALSIZE;
		dial = dial % DIALSIZE;

		if (dial == 0) password++;
	}

	printf("Password is %d\n", password);
	return 0;
}
