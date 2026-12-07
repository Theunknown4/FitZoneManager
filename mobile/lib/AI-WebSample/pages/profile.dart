import 'package:material_ui/material_ui.dart';

class ProfilePage extends StatelessWidget {
  const ProfilePage({super.key});
  @override
  Widget build(BuildContext context) => ListView(
    padding: const EdgeInsets.all(24),
    children: const [
      CircleAvatar(radius: 38, child: Icon(Icons.person, size: 42)),
      SizedBox(height: 16),
      Center(
        child: Text(
          'Alex Runner',
          style: TextStyle(fontSize: 22, fontWeight: FontWeight.bold),
        ),
      ),
      SizedBox(height: 8),
      Center(child: Text('FitZone member')),
    ],
  );
}
